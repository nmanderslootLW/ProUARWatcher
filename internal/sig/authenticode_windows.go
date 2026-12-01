//go:build windows

// Copied from LiquidwareSparks/ProUAppRestrictionsCreator v1.0.12 (authenticode_windows.go, read 2026-11-26);
// CheckBoth added for AR Watcher.

package sig

// Authenticode signer lookup, the same answer Get-AuthenticodeSignature gives:
// first the signature embedded in the file, and if there is none, the system
// catalogs (most Windows binaries in System32 are catalog-signed, not embedded).
// Signer = the CN of the signing certificate's subject, exactly as written.
//
// Revocation is not checked (WTD_REVOKE_NONE, cache-only URL retrieval): the
// scan must not go to the network for every file. A revoked certificate can
// therefore still show as Valid here.

import (
	"encoding/hex"
	"fmt"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	modwintrust = windows.NewLazySystemDLL("wintrust.dll")

	procWTHelperProvDataFromStateData        = modwintrust.NewProc("WTHelperProvDataFromStateData")
	procWTHelperGetProvSignerFromChain       = modwintrust.NewProc("WTHelperGetProvSignerFromChain")
	procCryptCATAdminAcquireContext2         = modwintrust.NewProc("CryptCATAdminAcquireContext2")
	procCryptCATAdminReleaseContext          = modwintrust.NewProc("CryptCATAdminReleaseContext")
	procCryptCATAdminCalcHashFromFileHandle2 = modwintrust.NewProc("CryptCATAdminCalcHashFromFileHandle2")
	procCryptCATAdminEnumCatalogFromHash     = modwintrust.NewProc("CryptCATAdminEnumCatalogFromHash")
	procCryptCATAdminReleaseCatalogContext   = modwintrust.NewProc("CryptCATAdminReleaseCatalogContext")
	procCryptCATCatalogInfoFromContext       = modwintrust.NewProc("CryptCATCatalogInfoFromContext")
)

// DRIVER_ACTION_VERIFY {F750E6C3-38EE-11d1-85E5-00C04FC295EE}
var driverActionVerify = windows.GUID{Data1: 0xF750E6C3, Data2: 0x38EE, Data3: 0x11d1,
	Data4: [8]byte{0x85, 0xE5, 0x00, 0xC0, 0x4F, 0xC2, 0x95, 0xEE}}

const (
	wtdChoiceCatalog = 2

	trustENoSignature        = 0x800B0100
	trustESubjectFormUnknown = 0x800B0003
	trustEProviderUnknown    = 0x800B0001
	trustEBadDigest          = 0x80096010
	certEUntrustedRoot       = 0x800B0109
	trustEExplicitDistrust   = 0x800B0111
	cryptEBadMsg             = 0x8009200D
	nteBadAlgID              = 0x80090008
)

// WINTRUST_CATALOG_INFO
type wintrustCatalogInfo struct {
	Size                 uint32
	CatalogVersion       uint32
	CatalogFilePath      *uint16
	MemberTag            *uint16
	MemberFilePath       *uint16
	MemberFile           windows.Handle
	CalculatedFileHash   *byte
	CalculatedFileHashSz uint32
	CatalogContext       uintptr
	CatAdmin             windows.Handle
}

// CATALOG_INFO
type catalogInfo struct {
	Size        uint32
	CatalogFile [windows.MAX_PATH]uint16
}

// sigChecker has no state of its own. The catalog context is acquired per file:
// a hash can sit in several catalogs (e.g. Office's RestartAgent.exe in one
// signed "Microsoft Windows" and one signed "Microsoft Corporation"), and a
// context reused across files returns whichever catalog it saw last. A fresh
// context per file gives the same first catalog Get-AuthenticodeSignature finds.
type sigChecker struct{}

func newSigChecker() *sigChecker { return &sigChecker{} }

func (c *sigChecker) Close() {}

func acquireCatAdmin(alg string) windows.Handle {
	var h windows.Handle
	algPtr, _ := windows.UTF16PtrFromString(alg)
	r, _, _ := procCryptCATAdminAcquireContext2.Call(uintptr(unsafe.Pointer(&h)),
		uintptr(unsafe.Pointer(&driverActionVerify)), uintptr(unsafe.Pointer(algPtr)), 0, 0)
	if r == 0 {
		return 0
	}
	return h
}

// Check returns the signer CN ("" if none), a status named like
// System.Management.Automation.SignatureStatus and a short reason when the status
// alone does not say why ("untrusted root", "chain incomplete", ...).
func (c *sigChecker) Check(path string) (signer, status, reason string) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return "", "UnknownError", "invalid path"
	}
	// Same order as PowerShell's SignatureHelper: a valid catalog signature wins,
	// otherwise the embedded one. A file with both (many Microsoft binaries:
	// embedded "Microsoft Corporation", catalog "Microsoft Windows") therefore
	// gets the catalog signer, exactly as Get-AuthenticodeSignature shows it.
	catSigner, catCode, inCatalog := c.checkCatalog(p)
	if inCatalog && catCode == 0 {
		return catSigner, statusName(catCode), statusReason(catCode)
	}
	fi := windows.WinTrustFileInfo{Size: uint32(unsafe.Sizeof(windows.WinTrustFileInfo{})), FilePath: p}
	code, signer := verifyTrust(windows.WTD_CHOICE_FILE, unsafe.Pointer(&fi))
	if code != trustENoSignature && code != trustESubjectFormUnknown && code != trustEProviderUnknown {
		return signer, statusName(code), statusReason(code)
	}
	if inCatalog {
		return catSigner, statusName(catCode), statusReason(catCode)
	}
	return "", statusName(code), statusReason(code)
}

func (c *sigChecker) checkCatalog(p *uint16) (string, uint32, bool) {
	h, err := windows.CreateFile(p, windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return "", 0, false
	}
	defer windows.CloseHandle(h)

	for _, alg := range []string{"SHA256", "SHA1"} { // SHA1: older catalogs
		admin := acquireCatAdmin(alg)
		if admin == 0 {
			continue
		}
		signer, code, found := catalogVerify(admin, h, p)
		procCryptCATAdminReleaseContext.Call(uintptr(admin), 0)
		if found {
			return signer, code, true
		}
	}
	return "", 0, false
}

func catalogVerify(admin, h windows.Handle, p *uint16) (string, uint32, bool) {
	hash := make([]byte, 64)
	size := uint32(len(hash))
	r, _, _ := procCryptCATAdminCalcHashFromFileHandle2.Call(uintptr(admin), uintptr(h),
		uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&hash[0])), 0)
	if r == 0 || size == 0 {
		return "", 0, false
	}
	hash = hash[:size]
	catInfo, _, _ := procCryptCATAdminEnumCatalogFromHash.Call(uintptr(admin),
		uintptr(unsafe.Pointer(&hash[0])), uintptr(size), 0, 0)
	if catInfo == 0 {
		return "", 0, false
	}
	defer procCryptCATAdminReleaseCatalogContext.Call(uintptr(admin), catInfo, 0)
	ci := catalogInfo{Size: uint32(unsafe.Sizeof(catalogInfo{}))}
	if r, _, _ = procCryptCATCatalogInfoFromContext.Call(catInfo, uintptr(unsafe.Pointer(&ci)), 0); r == 0 {
		return "", 0, false
	}
	tag, _ := windows.UTF16PtrFromString(strings.ToUpper(hex.EncodeToString(hash)))
	info := wintrustCatalogInfo{
		Size:                 uint32(unsafe.Sizeof(wintrustCatalogInfo{})),
		CatalogFilePath:      &ci.CatalogFile[0],
		MemberTag:            tag,
		MemberFilePath:       p,
		MemberFile:           h,
		CalculatedFileHash:   &hash[0],
		CalculatedFileHashSz: size,
		CatAdmin:             admin,
	}
	code, signer := verifyTrust(wtdChoiceCatalog, unsafe.Pointer(&info))
	return signer, code, true
}

// verifyTrust runs WinVerifyTrust and reads the signer from its state data
// before closing it. The signer is read even when the chain does not verify
// (NotTrusted, HashMismatch) so the column still shows who signed it.
func verifyTrust(choice uint32, union unsafe.Pointer) (uint32, string) {
	data := windows.WinTrustData{
		Size:                            uint32(unsafe.Sizeof(windows.WinTrustData{})),
		UIChoice:                        windows.WTD_UI_NONE,
		RevocationChecks:                windows.WTD_REVOKE_NONE,
		UnionChoice:                     choice,
		FileOrCatalogOrBlobOrSgnrOrCert: union,
		StateAction:                     windows.WTD_STATEACTION_VERIFY,
		ProvFlags:                       windows.WTD_CACHE_ONLY_URL_RETRIEVAL,
	}
	err := windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, &data)
	var code uint32
	if err != nil {
		if errno, ok := err.(syscall.Errno); ok {
			code = uint32(errno)
		} else {
			code = 0xFFFFFFFF
		}
	}
	signer := ""
	if data.StateData != 0 {
		signer = signerFromState(data.StateData)
		data.StateAction = windows.WTD_STATEACTION_CLOSE
		windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, &data)
	}
	return code, signer
}

func signerFromState(state windows.Handle) string {
	prov, _, _ := procWTHelperProvDataFromStateData.Call(uintptr(state))
	if prov == 0 {
		return ""
	}
	sgnr, _, _ := procWTHelperGetProvSignerFromChain.Call(prov, 0, 0, 0)
	if sgnr == 0 {
		return ""
	}
	// The pointers below are owned by WinVerifyTrust's state data, which stays
	// alive until WTD_STATEACTION_CLOSE; they are not Go memory.
	s := *(**cryptProviderSgnr)(unsafe.Pointer(&sgnr))
	if s.CertChainCount == 0 || s.CertChain == nil {
		return ""
	}
	if s.CertChain.Cert == nil {
		return ""
	}
	return certCN(s.CertChain.Cert)
}

// certCN returns the subject CN; a certificate without a CN falls back to the
// simple display name (O, OU or e-mail), like the Subject's first RDN would.
func certCN(cert *windows.CertContext) string {
	oid := []byte("2.5.4.3\x00")
	get := func(typ uint32, para unsafe.Pointer) string {
		n := windows.CertGetNameString(cert, typ, 0, para, nil, 0)
		if n <= 1 {
			return ""
		}
		buf := make([]uint16, n)
		windows.CertGetNameString(cert, typ, 0, para, &buf[0], n)
		return windows.UTF16ToString(buf)
	}
	if cn := get(windows.CERT_NAME_ATTR_TYPE, unsafe.Pointer(&oid[0])); cn != "" {
		return cn
	}
	return get(windows.CERT_NAME_SIMPLE_DISPLAY_TYPE, nil)
}

// statusName maps a WinVerifyTrust result the way PowerShell's SignatureHelper
// does, so the Signature column reads like Get-AuthenticodeSignature's Status.
// An expired, revoked or unchained certificate, and one whose root is not trusted
// (CoseSignTool.exe of the Windows ADK, 2026-10-28), is "UnknownError" there too;
// statusReason says which.
func statusName(code uint32) string {
	switch code {
	case 0:
		return "Valid"
	case nteBadAlgID:
		return "Incompatible"
	case trustENoSignature:
		return "NotSigned"
	case trustEBadDigest, cryptEBadMsg:
		return "HashMismatch"
	case trustEProviderUnknown:
		return "NotSupportedFileFormat"
	case trustEExplicitDistrust:
		return "NotTrusted"
	}
	return "UnknownError"
}

// cryptProviderSgnr is the start of CRYPT_PROVIDER_SGNR (only the fields used).
type cryptProviderSgnr struct {
	Size           uint32
	VerifyAsOf     windows.Filetime
	CertChainCount uint32
	CertChain      *cryptProviderCert
}

// cryptProviderCert is the start of CRYPT_PROVIDER_CERT.
type cryptProviderCert struct {
	Size uint32
	Cert *windows.CertContext
}

// statusReason is a short explanation of a WinVerifyTrust result for the Signature
// column ("UnknownError · untrusted root"). "" when the status says it all.
func statusReason(code uint32) string {
	switch code {
	case 0, trustENoSignature:
		return ""
	case certEUntrustedRoot:
		return "untrusted root"
	case 0x800B010A: // CERT_E_CHAINING
		return "chain incomplete"
	case 0x800B0101: // CERT_E_EXPIRED
		return "expired"
	case 0x800B010C: // CERT_E_REVOKED
		return "revoked"
	case trustEExplicitDistrust:
		return "explicitly distrusted"
	case trustEBadDigest, cryptEBadMsg:
		return "file changed"
	case 0x800B010D: // CERT_E_UNTRUSTEDTESTROOT
		return "test root"
	case 0x800B0110: // CERT_E_WRONG_USAGE
		return "not a code signing certificate"
	case 0x80096002: // TRUST_E_NO_SIGNER_CERT
		return "no signer certificate"
	case 0x80096004: // TRUST_E_CERT_SIGNATURE
		return "certificate signature invalid"
	case 0x80096005: // TRUST_E_TIME_STAMP
		return "timestamp invalid"
	case 0x80092013: // CRYPT_E_REVOCATION_OFFLINE
		return "revocation check offline"
	case 0x800B0004: // TRUST_E_SUBJECT_NOT_TRUSTED
		return "subject not trusted"
	case nteBadAlgID:
		return "unsupported algorithm"
	case trustEProviderUnknown, trustESubjectFormUnknown:
		return "not a signable file"
	case 0x80092003: // CRYPT_E_FILE_ERROR
		return "file could not be read"
	}
	return fmt.Sprintf("0x%08X", code)
}

//go:build windows

package sig

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Signature is what the collector records about a file's Authenticode signatures. The catalog and the embedded
// signature are recorded apart: which of them a ProfileUnity Signed rule compares is decided by the knowledge file,
// not here.
type Signature struct {
	Kind           string `json:"kind"`               // signer Get-AuthenticodeSignature reports: catalog, embedded, none
	SignerCN       string `json:"signerCN,omitempty"` // subject CN exactly as written
	Status         string `json:"status"`             // PowerShell status name (Valid, NotSigned, UnknownError, ...)
	Trusted        bool   `json:"trusted"`
	EmbeddedCN     string `json:"embeddedCN,omitempty"`
	EmbeddedStatus string `json:"embeddedStatus,omitempty"`
	CatalogCN      string `json:"catalogCN,omitempty"`
	CatalogStatus  string `json:"catalogStatus,omitempty"`
}

// CheckBoth returns both signatures of path.
func (c *sigChecker) CheckBoth(path string) Signature {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return Signature{Kind: "none", Status: "UnknownError"}
	}
	var s Signature
	catSigner, catCode, inCatalog := c.checkCatalog(p)
	if inCatalog {
		s.CatalogCN, s.CatalogStatus = catSigner, statusName(catCode)
	}
	fi := windows.WinTrustFileInfo{Size: uint32(unsafe.Sizeof(windows.WinTrustFileInfo{})), FilePath: p}
	code, signer := verifyTrust(windows.WTD_CHOICE_FILE, unsafe.Pointer(&fi))
	embedded := code != trustENoSignature && code != trustESubjectFormUnknown && code != trustEProviderUnknown
	if embedded {
		s.EmbeddedCN, s.EmbeddedStatus = signer, statusName(code)
	}
	switch {
	case inCatalog && catCode == 0:
		s.Kind, s.SignerCN, s.Status = "catalog", catSigner, statusName(catCode)
	case embedded:
		s.Kind, s.SignerCN, s.Status = "embedded", signer, statusName(code)
	case inCatalog:
		s.Kind, s.SignerCN, s.Status = "catalog", catSigner, statusName(catCode)
	default:
		s.Kind, s.Status = "none", statusName(code)
	}
	s.Trusted = s.Status == "Valid"
	return s
}

// Checker is the exported handle on the signature checker.
type Checker = sigChecker

// NewChecker returns a signature checker.
func NewChecker() *Checker { return newSigChecker() }

// Version is the file version resource.
type Version struct {
	Company      string `json:"company,omitempty"`
	Product      string `json:"product,omitempty"`
	FileVersion  string `json:"fileVersion,omitempty"`
	OriginalName string `json:"originalName,omitempty"`
}

// ReadVersion reads the version resource of path; empty when there is none.
func ReadVersion(path string) Version {
	var v Version
	size, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil || size == 0 {
		return v
	}
	buf := make([]byte, size)
	if windows.GetFileVersionInfo(path, 0, size, unsafe.Pointer(&buf[0])) != nil {
		return v
	}
	var tp unsafe.Pointer
	var tl uint32
	// The translation table first, then the code pages other readers fall back to (FileVersionInfo does the same):
	// some packaged apps carry strings under a language their table does not list.
	var langs []string
	if windows.VerQueryValue(unsafe.Pointer(&buf[0]), `\VarFileInfo\Translation`, unsafe.Pointer(&tp), &tl) == nil && tl >= 4 {
		t := (*[2]uint16)(tp)
		langs = append(langs, fmt.Sprintf("%04x%04x", t[0], t[1]))
	}
	langs = append(langs, "040904b0", "040904e4", "04090000", "000004b0", "000004e4")
	get := func(name string) string {
		for _, lang := range langs {
			var p unsafe.Pointer
			var n uint32
			if windows.VerQueryValue(unsafe.Pointer(&buf[0]), `\StringFileInfo\`+lang+`\`+name, unsafe.Pointer(&p), &n) == nil && n > 0 {
				if s := windows.UTF16ToString(unsafe.Slice((*uint16)(p), n)); s != "" {
					return s
				}
			}
		}
		return ""
	}
	v.Company, v.Product, v.FileVersion, v.OriginalName = get("CompanyName"), get("ProductName"), get("FileVersion"), get("OriginalFilename")
	return v
}

// HashFile returns the SHA-256 (hex) and size of path.
func HashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

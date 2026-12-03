// Package export writes the proposed rules as a ProfileUnity configuration export the Console can import
// (DESIGN.md section 7). Every field comes from reference.json, a configuration export envelope of 6.9.5.9783 taken
// from SessionLab's generated configurations (imported and deployed in lab runs) and reduced to Contoso names. No
// field name is made up here: a field the reference lacks stops the export.
package export

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"arwatcher/internal/ojson"
	"arwatcher/internal/recommend"
)

//go:embed reference.json
var reference []byte

// arFields are the members of an AR item, in the order SessionLab's generator writes them.
var arFields = []string{"Action", "Match", "Value", "HideApplication", "ProgramsAndFeaturesName", "Filter", "FilterId",
	"Description", "Disabled", "Sequence"}

// configFields must exist in the reference configuration; they are the ones this package sets.
var configFields = []string{"ApplicationRestrictions", "Comments", "Name", "Id", "DateCreated", "DateLastModified",
	"EnableFilter", "Filter", "FilterId", "Disabled"}

// Build returns the export file's bytes (UTF-8, CRLF, as the Console writes it).
func Build(r *recommend.Result, now time.Time) ([]byte, string, error) {
	env, err := ojson.ParseObject(reference)
	if err != nil {
		return nil, "", fmt.Errorf("reference: %w", err)
	}
	for _, k := range []string{"DateExported", "ProuVersion", "Configurations", "Filters"} {
		if !env.Has(k) {
			return nil, "", fmt.Errorf("reference envelope has no %s", k)
		}
	}
	cfgs := env.List("Configurations")
	if len(cfgs) != 1 {
		return nil, "", fmt.Errorf("reference holds %d configurations, 1 expected", len(cfgs))
	}
	cfg := cfgs[0].(*ojson.Object)
	for _, k := range configFields {
		if !cfg.Has(k) {
			return nil, "", fmt.Errorf("reference configuration has no %s", k)
		}
	}
	items := []any{}
	for _, rule := range r.Rules {
		items = append(items, ojson.NewObject(
			ojson.KV{Key: arFields[0], Val: rule.Action},
			ojson.KV{Key: arFields[1], Val: rule.Match},
			ojson.KV{Key: arFields[2], Val: rule.Value},
			ojson.KV{Key: arFields[3], Val: false},
			ojson.KV{Key: arFields[4], Val: ""},
			ojson.KV{Key: arFields[5], Val: nil},
			ojson.KV{Key: arFields[6], Val: nil},
			ojson.KV{Key: arFields[7], Val: clip(rule.Description, 250)},
			ojson.KV{Key: arFields[8], Val: false},
			ojson.KV{Key: arFields[9], Val: rule.Seq}))
	}
	name := "ARWatcher-" + r.Name
	stamp := now.UTC().Format("2006-01-02T15:04:05Z")
	env.Set("DateExported", stamp)
	cfg.Set("ApplicationRestrictions", items)
	cfg.Set("Name", name)
	cfg.Set("Comments", fmt.Sprintf("%s %s (Internal - Liquidware only): proposed Application Restrictions, %d rules, "+
		"recorded %s to %s. Review before use.", r.Tool, r.Version, len(items), day(r.Period[0]), day(r.Period[1])))
	cfg.Set("Id", newID())
	cfg.Set("DateCreated", stamp)
	cfg.Set("DateLastModified", stamp)
	// No configuration filter: the admin sets one in the Console before deploying.
	cfg.Set("EnableFilter", false)
	cfg.Set("Filter", nil)
	cfg.Set("FilterId", "")
	cfg.Set("Disabled", false)
	b, err := ojson.MarshalPython(env)
	if err != nil {
		return nil, "", err
	}
	return b, "Configuration-" + name + ".json", nil
}

func newID() string {
	b := make([]byte, 12)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func day(t string) string {
	if len(t) >= 10 {
		return t[:10]
	}
	return t
}

func clip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.TrimSpace(s[:n-3]) + "..."
}

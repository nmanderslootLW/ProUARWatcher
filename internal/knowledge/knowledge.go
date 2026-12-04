// Package knowledge loads rules-knowledge.json (DESIGN.md section 8). Code only knows effect kinds; what a lab or the
// docs established lives in the file. Unknown kinds are refused, so a typo never silently changes advice.
package knowledge

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Effect is the machine-readable part of an entry; which fields apply depends on Kind.
type Effect struct {
	Kind            string `json:"kind"`
	Match           *int   `json:"match,omitempty"`
	Action          *int   `json:"action,omitempty"`
	Value           string `json:"value,omitempty"`
	Reason          string `json:"reason,omitempty"`
	Position        string `json:"position,omitempty"`
	Class           string `json:"class,omitempty"`
	Compare         string `json:"compare,omitempty"`
	RequireTrusted  *bool  `json:"requireTrusted,omitempty"`
	CatalogAccepted *bool  `json:"catalogAccepted,omitempty"`
	MappedDrive     string `json:"mappedDrive,omitempty"`
	Order           []int  `json:"order,omitempty"`
	Text            string `json:"text,omitempty"`
	AppliesTo       string `json:"appliesTo,omitempty"`
}

// Entry is one piece of knowledge with its label and source.
type Entry struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Internal  bool   `json:"internal"`
	Reviewed  *bool  `json:"reviewed,omitempty"`
	Source    string `json:"source"`
	Statement string `json:"statement"`
	Effect    Effect `json:"effect"`
}

type file struct {
	Schema           int      `json:"schema"`
	KnowledgeVersion string   `json:"knowledgeVersion"`
	Include          []string `json:"include"`
	Entries          []Entry  `json:"entries"`
}

var kinds = map[string]bool{"denyRule": true, "allowRule": true, "matchRanking": true, "signedMatch": true,
	"pathResolution": true, "builtInRule": true, "neverAllowClass": true, "note": true,
	"record": true} // record: a finding kept for the design, no effect on rules or text

var labels = map[string]bool{"VERIFIED": true, "DOCS": true, "ASSUMED": true, "UNKNOWN": true}

// Set is the loaded knowledge. Later entries with the same id replace earlier ones (an include is loaded first).
type Set struct {
	Version string
	Files   []string
	Entries []Entry
}

// Load reads path and its includes (relative to path's folder).
func Load(path string) (*Set, error) {
	s := &Set{}
	if err := s.load(path, 0); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Set) load(path string, depth int) error {
	if depth > 4 {
		return fmt.Errorf("%s: includes nested too deep", path)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var f file
	if err := json.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if f.Schema != 1 {
		return fmt.Errorf("%s: schema %d not supported (1 expected)", path, f.Schema)
	}
	for _, inc := range f.Include {
		if err := s.load(filepath.Join(filepath.Dir(path), inc), depth+1); err != nil {
			return err
		}
	}
	for i, e := range f.Entries {
		if e.ID == "" {
			return fmt.Errorf("%s: entry %d has no id", path, i+1)
		}
		if !kinds[e.Effect.Kind] {
			return fmt.Errorf("%s: entry %s: unknown effect kind %q", path, e.ID, e.Effect.Kind)
		}
		if !labels[e.Label] {
			return fmt.Errorf("%s: entry %s: label %q is not VERIFIED, DOCS, ASSUMED or UNKNOWN", path, e.ID, e.Label)
		}
		if (e.Effect.Kind == "denyRule" || e.Effect.Kind == "allowRule" || e.Effect.Kind == "builtInRule") &&
			(e.Effect.Match == nil || *e.Effect.Match < 0 || *e.Effect.Match > 5 || e.Effect.Value == "") {
			return fmt.Errorf("%s: entry %s: a rule needs match 0-5 and a value", path, e.ID)
		}
		s.put(e)
	}
	s.Files = append(s.Files, path)
	if f.KnowledgeVersion != "" {
		s.Version = f.KnowledgeVersion
	}
	return nil
}

func (s *Set) put(e Entry) {
	for i := range s.Entries {
		if s.Entries[i].ID == e.ID {
			s.Entries[i] = e
			return
		}
	}
	s.Entries = append(s.Entries, e)
}

// Of returns the entries of one kind, in load order.
func (s *Set) Of(kind string) []Entry {
	var out []Entry
	for _, e := range s.Entries {
		if e.Effect.Kind == kind {
			out = append(out, e)
		}
	}
	return out
}

// SignedPolicy merges the signedMatch entries: whether Signed needs a trusted chain and whether catalog-signed
// programs may be covered by a Signed rule (nil: not established).
type SignedPolicy struct {
	RequireTrusted  bool
	CatalogAccepted *bool
	IDs             []string
}

// Signed returns the merged signedMatch policy (default: trusted chain required, catalog not established).
func (s *Set) Signed() SignedPolicy {
	p := SignedPolicy{RequireTrusted: true}
	for _, e := range s.Of("signedMatch") {
		if e.Effect.RequireTrusted != nil {
			p.RequireTrusted = *e.Effect.RequireTrusted
		}
		if e.Effect.CatalogAccepted != nil {
			p.CatalogAccepted = e.Effect.CatalogAccepted
		}
		p.IDs = append(p.IDs, e.ID)
	}
	return p
}

// Ranking is the precedence of match types when several rules match (empty when the knowledge has none).
type Ranking struct {
	Order []int
	IDs   []string
}

// Ranking returns the last matchRanking entry.
func (s *Set) Ranking() Ranking {
	var r Ranking
	for _, e := range s.Of("matchRanking") {
		r = Ranking{Order: e.Effect.Order, IDs: []string{e.ID}}
	}
	return r
}

// NeverAllow returns the classes no Allow may be proposed for, with the entry ids per class.
func (s *Set) NeverAllow() map[string][]string {
	m := map[string][]string{}
	for _, e := range s.Of("neverAllowClass") {
		m[e.Effect.Class] = append(m[e.Effect.Class], e.ID)
	}
	return m
}

// Get returns an entry by id.
func (s *Set) Get(id string) (Entry, bool) {
	for _, e := range s.Entries {
		if e.ID == id {
			return e, true
		}
	}
	return Entry{}, false
}

// AnyInternal says whether one of ids is an internal entry.
func (s *Set) AnyInternal(ids []string) bool {
	for _, id := range ids {
		if e, ok := s.Get(id); ok && e.Internal {
			return true
		}
	}
	return false
}

// Unreviewed lists internal entries not marked reviewed.
func (s *Set) Unreviewed() []string {
	var out []string
	for _, e := range s.Entries {
		if e.Internal && (e.Reviewed == nil || !*e.Reviewed) {
			out = append(out, e.ID)
		}
	}
	return out
}

// Counts returns "VERIFIED 3, DOCS 2" style counts per label.
func (s *Set) Counts() string {
	m := map[string]int{}
	for _, e := range s.Entries {
		m[e.Label]++
	}
	var parts []string
	for _, l := range []string{"VERIFIED", "DOCS", "ASSUMED", "UNKNOWN"} {
		if m[l] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", l, m[l]))
		}
	}
	return strings.Join(parts, ", ")
}

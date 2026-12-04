package recommend

import (
	"regexp"
	"sort"
	"strings"
)

// Blocked is one program ProfileUnity Application Restrictions blocked during the recording (events 5002/5003),
// for tuning a rule set once AR is on (DESIGN.md section 17).
//
// An event is linked to a program of the recording by its event data: a data string equal to the program's path. No
// position in the event data is assumed. When the collector recorded the start, the viewer knows the signer, the hash
// and whether users can write to the place; otherwise only what the event itself holds.
type Blocked struct {
	Image  string   `json:"image"`
	Events int      `json:"events"`
	IDs    []int    `json:"ids"`
	Hosts  []string `json:"hosts"`
	First  string   `json:"first"`
	Last   string   `json:"last"`
	Linked bool     `json:"linked"`         // the start is in the recording (see Evaluation.Programs for the details)
	Hash   string   `json:"hash,omitempty"` // a SHA-256 found in the event data, when not linked
}

var (
	exePath = regexp.MustCompile(`(?i)^([a-z]:\\|\\\\).+\.exe$`)
	sha256  = regexp.MustCompile(`^[0-9A-Fa-f]{64}$`)
)

// blockEvents groups the block events (5002, 5003) per program. Events for an excluded path are left out, as their
// starts are.
func blockEvents(events []AREvent, progs map[string]*prog, exclude []string) []Blocked {
	by := map[string]*Blocked{}
	hosts := map[string]map[string]bool{}
	for _, e := range events {
		if e.ID != 5002 && e.ID != 5003 {
			continue
		}
		image, linked, hash := "", false, ""
		for _, s := range e.Data {
			if p, ok := progs[strings.ToLower(s)]; ok {
				image, linked = p.image, true
				break
			}
		}
		for _, s := range e.Data {
			if image == "" && exePath.MatchString(s) {
				image = s
			}
			if hash == "" && sha256.MatchString(s) {
				hash = strings.ToLower(s)
			}
		}
		if image == "" || excluded(image, exclude) {
			continue
		}
		key := strings.ToLower(image)
		b := by[key]
		if b == nil {
			b = &Blocked{Image: image, IDs: []int{}, Hosts: []string{}, First: e.Time, Last: e.Time}
			by[key], hosts[key] = b, map[string]bool{}
		}
		b.Events++
		b.Linked = b.Linked || linked
		if !containsInt(b.IDs, e.ID) {
			b.IDs = append(b.IDs, e.ID)
		}
		if e.Host != "" && !hosts[key][e.Host] {
			hosts[key][e.Host] = true
			b.Hosts = append(b.Hosts, e.Host)
		}
		if e.Time < b.First {
			b.First = e.Time
		}
		if e.Time > b.Last {
			b.Last = e.Time
		}
		if !b.Linked && hash != "" {
			b.Hash = hash
		}
	}
	out := []Blocked{}
	for _, b := range by {
		if b.Linked {
			b.Hash = ""
		}
		sort.Ints(b.IDs)
		sort.Strings(b.Hosts)
		out = append(out, *b)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Events != out[j].Events {
			return out[i].Events > out[j].Events
		}
		return strings.ToLower(out[i].Image) < strings.ToLower(out[j].Image)
	})
	return out
}

func containsInt(l []int, v int) bool {
	for _, x := range l {
		if x == v {
			return true
		}
	}
	return false
}

package recommend

import (
	"fmt"
	"sort"
	"strings"

	"arwatcher/internal/knowledge"
)

// Option kinds: the ways to allow the programs of one group.
const (
	OptSigned  = "signed"
	OptFolders = "folders"
	OptHashes  = "hashes"
)

// Option is one way to allow the programs of a group, with the rules it takes.
type Option struct {
	Kind        string `json:"kind"`
	Label       string `json:"label"`
	Rules       []Rule `json:"rules"`
	Note        string `json:"note"`
	Unavailable string `json:"unavailable,omitempty"` // why this way does not fit these programs
}

// Choice is a group of programs (one signer, or one folder for unsigned programs) the proposal allows by signature
// or by folder, with the other ways to allow the same programs, so an admin or the customer can choose.
type Choice struct {
	Group    string   `json:"group"`
	Programs []string `json:"programs"`
	Starts   int      `json:"starts"`
	Proposed string   `json:"proposed"`         // the option kind the proposal uses
	Chosen   string   `json:"chosen,omitempty"` // the option kind in the chosen set (Compose); "" when none or mixed
	Options  []Option `json:"options"`
}

// Choices lists, for the programs the proposal r allows in steps Signed and Starts With, per group the ways to allow
// them. Groups with only one way are left out.
func (d *Data) Choices(r *Result, k *knowledge.Set) []Choice {
	proposed := map[string]string{} // program (lower case) -> option kind of the proposal rule
	for _, rule := range r.Rules {
		kind := ""
		switch rule.Step {
		case "signed":
			kind = OptSigned
		case "startsWith":
			kind = OptFolders
		default:
			continue
		}
		for _, img := range rule.Covers.Programs {
			if _, ok := proposed[strings.ToLower(img)]; !ok {
				proposed[strings.ToLower(img)] = kind
			}
		}
	}
	groups := map[string][]*prog{}
	for key := range proposed {
		p := d.progs[key]
		if p == nil {
			continue
		}
		g := ""
		if p.signer != "" && p.trusted {
			g = p.signer
		} else if f, _ := ruleFolder(p); f != "" {
			g = f
		}
		if g != "" {
			groups[g] = append(groups[g], p)
		}
	}
	sp := k.Signed()
	out := []Choice{}
	for g, ps := range groups {
		sort.Slice(ps, func(i, j int) bool { return ps[i].lower < ps[j].lower })
		c := Choice{Group: g, Proposed: proposed[ps[0].lower]}
		for _, p := range ps {
			c.Programs = append(c.Programs, p.image)
			c.Starts += p.starts
			if proposed[p.lower] == OptSigned {
				c.Proposed = OptSigned
			}
		}
		c.Options = []Option{signedOption(g, ps, sp), foldersOption(ps), hashesOption(ps)}
		n := 0
		for _, o := range c.Options {
			if o.Unavailable == "" {
				n++
			}
		}
		if n >= 2 {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Starts != out[j].Starts {
			return out[i].Starts > out[j].Starts
		}
		return out[i].Group < out[j].Group
	})
	return out
}

func signedOption(g string, ps []*prog, sp knowledge.SignedPolicy) Option {
	o := Option{Kind: OptSigned, Label: "Signed: " + g,
		Note: "1 rule. Also allows other and newer programs with this signature, also ones not seen in the recording."}
	var ids []string
	for _, p := range ps {
		if p.signer != g {
			o.Unavailable = "not every program has this signature"
			return o
		}
		ok, k := signedUsable(p, sp)
		if !ok {
			o.Unavailable = "the knowledge does not accept this signature for a Signed rule (" + p.image + ")"
			return o
		}
		ids = k
	}
	o.Rules = []Rule{{Action: ActionAllow, Match: MatchSigned, Value: g, Step: "signed", Knowledge: ids,
		Reason: "trusted signature, not in a user-writable folder: one rule per signer covers all its programs"}}
	return o
}

func foldersOption(ps []*prog) Option {
	o := Option{Kind: OptFolders, Label: "Folders"}
	seen := map[string]bool{}
	for _, p := range ps {
		if p.writable {
			o.Unavailable = "users can write to the folder of " + p.image
			return o
		}
		f, why := ruleFolder(p)
		if f == "" {
			o.Unavailable = why + " (" + p.image + ")"
			return o
		}
		if !seen[strings.ToLower(f)] {
			seen[strings.ToLower(f)] = true
			o.Rules = append(o.Rules, Rule{Action: ActionAllow, Match: MatchStartsWith, Value: f, Step: "startsWith",
				Reason: "product folder users cannot write to"})
		}
	}
	sort.Slice(o.Rules, func(i, j int) bool { return strings.ToLower(o.Rules[i].Value) < strings.ToLower(o.Rules[j].Value) })
	o.Label = fmt.Sprintf("Folders (%d)", len(o.Rules))
	o.Note = fmt.Sprintf("%d rule(s). Also allows other and newer programs in these folders; users cannot write there.", len(o.Rules))
	return o
}

func hashesOption(ps []*prog) Option {
	o := Option{Kind: OptHashes, Label: "Hashes"}
	for _, p := range ps {
		if len(p.shas) == 0 {
			o.Unavailable = "the hash of " + p.image + " is not known"
			return o
		}
		shas := make([]string, 0, len(p.shas))
		for s := range p.shas {
			shas = append(shas, s)
		}
		sort.Strings(shas)
		for _, s := range shas {
			o.Rules = append(o.Rules, Rule{Action: ActionAllow, Match: MatchHash, Value: s, Step: "hash",
				Reason: "this exact file: " + p.image})
		}
	}
	o.Label = fmt.Sprintf("Hashes (%d)", len(o.Rules))
	o.Note = fmt.Sprintf("%d rule(s). Only these exact files; every update changes the hash, so the set has to be renewed after updates.", len(o.Rules))
	return o
}

// chosenKinds sets Choice.Chosen from the rules that are on: the option whose rules are all there.
func chosenKinds(cs []Choice, rules []Rule, on []bool) []Choice {
	have := map[string]bool{}
	for i, r := range rules {
		if i < len(on) && on[i] {
			have[fmt.Sprint(r.Action, "|", r.Match, "|", strings.ToLower(r.Value))] = true
		}
	}
	out := make([]Choice, len(cs))
	for i, c := range cs {
		c.Chosen = ""
		for _, o := range c.Options {
			if o.Unavailable != "" || len(o.Rules) == 0 {
				continue
			}
			all := true
			for _, r := range o.Rules {
				if !have[fmt.Sprint(r.Action, "|", r.Match, "|", strings.ToLower(r.Value))] {
					all = false
					break
				}
			}
			if all {
				c.Chosen = o.Kind
				break
			}
		}
		out[i] = c
	}
	return out
}

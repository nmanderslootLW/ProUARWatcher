package recommend

import (
	"strings"

	"arwatcher/internal/knowledge"
)

// Compose builds the outputs (recommendation.json, report, Console configuration) from a rule set an admin chose in
// the viewer: the rules that are on, renumbered; programs no rule allows go to review. kept holds the programs (lower
// case path) the admin chose to keep blocked.
func (d *Data) Compose(rules []Rule, on []bool, kept map[string]bool, k *knowledge.Set) *Result {
	r := d.Header(k)
	ev := d.Evaluate(rules, on, k)
	for i, rule := range rules {
		if i >= len(on) || !on[i] {
			continue
		}
		rule.Seq = len(r.Rules) + 1
		rule.Covers = ev.Rules[i].Decides
		rule.Internal = rule.Internal || k.AnyInternal(rule.Knowledge)
		rule.Description = describe(rule) // always anew: the value or the counts may have changed in the viewer
		r.Rules = append(r.Rules, rule)
	}
	for _, o := range ev.Programs {
		var c cover
		c.add(d.progs[strings.ToLower(o.Image)])
		switch {
		case o.ByBuiltIn != "":
			r.Covered = append(r.Covered, Covered{Image: o.Image, By: "client built-in rule: " + o.ByBuiltIn, Internal: o.ByInternal, Starts: o.Starts})
		case o.Result == "blocked" && kept[strings.ToLower(o.Image)]:
			r.Review = append(r.Review, Review{Image: o.Image, Class: o.Class, UserWritable: o.UserWritable, Signer: o.Signer,
				Reason: "kept blocked: chosen in the viewer", Covers: c.done()})
		case o.Result == "blocked":
			r.Review = append(r.Review, Review{Image: o.Image, Class: o.Class, UserWritable: o.UserWritable, Signer: o.Signer,
				Reason: "no rule in the set allows it: it would be blocked", Suggestion: suggestion(o), Covers: c.done()})
		case o.Result == "denied":
			r.Review = append(r.Review, Review{Image: o.Image, Class: o.Class, UserWritable: o.UserWritable, Signer: o.Signer,
				Reason: "a Deny rule in the set blocks it", Covers: c.done()})
		}
	}
	r.Source = "viewer"
	r.Choices = chosenKinds(d.Propose(k).Choices, rules, on)
	r.Notes = Notes(ev.Mode, k)
	return r
}

// Notes: the remarks for a rule set, the knowledge file's notes first. mode is Evaluation.Mode.
func Notes(mode string, k *knowledge.Set) []Note {
	n := []Note{}
	for _, e := range k.Of("note") {
		n = append(n, Note{Text: e.Effect.Text, Label: e.Label, Knowledge: e.ID, Internal: e.Internal})
	}
	if mode != "denyAllExcept" {
		n = append(n, Note{Text: "The list does not start with an Allow rule, so it does not switch users to deny all, except."})
	}
	return n
}

func suggestion(o Outcome) string {
	for _, s := range o.Suggest {
		if s.Match == MatchSigned && o.Trusted {
			return "Allow Signed " + s.Value
		}
	}
	for _, s := range o.Suggest {
		if s.Match == MatchHash {
			return "Allow Hash " + s.Value
		}
	}
	return ""
}

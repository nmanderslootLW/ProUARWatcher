package recommend

import (
	"fmt"
	"sort"
	"strings"

	"arwatcher/internal/knowledge"
)

// Outcome is what a rule set does to one program of the recording.
type Outcome struct {
	Image        string   `json:"image"`
	Class        string   `json:"class"`
	UserWritable bool     `json:"userWritable"`
	Signer       string   `json:"signer,omitempty"`
	SignerKind   string   `json:"signerKind,omitempty"`
	Trusted      bool     `json:"trusted"`
	SHA256       string   `json:"sha256,omitempty"`
	Unreadable   bool     `json:"unreadable"`
	Starts       int      `json:"starts"`
	Users        []string `json:"users"`
	Hosts        []string `json:"hosts"`
	FirstSeen    string   `json:"firstSeen"`
	LastSeen     string   `json:"lastSeen"`
	Result       string   `json:"result"`              // allowed, denied, blocked (no rule applies in deny-all mode)
	By           int      `json:"by"`                  // index of the deciding rule, -1 when none
	ByBuiltIn    string   `json:"byBuiltIn,omitempty"` // a client built-in rule decided
	ByInternal   bool     `json:"byInternal"`
	Matching     []int    `json:"matching"` // indexes of the enabled rules that match
	Suggest      []Rule   `json:"suggest"`  // rules that would cover this program
}

// RuleStat is what one rule of the set does.
type RuleStat struct {
	Decides  Covers   `json:"decides"`  // programs for which this rule is the deciding one
	Matches  int      `json:"matches"`  // programs it matches (also where another rule decides)
	Warnings []string `json:"warnings"` // remarks, for example an Allow on a place users can write to
}

// Evaluation is the outcome of a rule set over the whole recording.
type Evaluation struct {
	Mode     string     `json:"mode"` // denyAllExcept, allowAllExcept, none
	Programs []Outcome  `json:"programs"`
	Rules    []RuleStat `json:"rules"`
	Counts   struct {
		Allowed       int `json:"allowed"`
		Denied        int `json:"denied"`
		Blocked       int `json:"blocked"`
		AllowedStarts int `json:"allowedStarts"`
		DeniedStarts  int `json:"deniedStarts"`
		BlockedStarts int `json:"blockedStarts"`
	} `json:"counts"`
}

// Evaluate applies rules (in order; on[i] false = switched off) and the client's built-in rules from the knowledge
// to every program. The mode follows the first rule that is on: an Allow first gives deny all, except.
func (d *Data) Evaluate(rules []Rule, on []bool, k *knowledge.Set) Evaluation {
	ev := Evaluation{Mode: "none", Programs: []Outcome{}, Rules: make([]RuleStat, len(rules))}
	for i := range rules {
		if i < len(on) && on[i] {
			if rules[i].Action == ActionAllow {
				ev.Mode = "denyAllExcept"
			} else {
				ev.Mode = "allowAllExcept"
			}
			break
		}
	}
	covers := make([]cover, len(rules))
	builtIns := k.Of("builtInRule")
	rank := k.Ranking().Order
	sp := k.Signed()
	list := d.sorted()
	writableAllow := make([]int, len(rules))
	for _, p := range list {
		o := outcome(p)
		var cands []cand
		for i, r := range rules {
			if i >= len(on) || !on[i] || !matches(r.Match, r.Value, p) {
				continue
			}
			if r.Match == MatchSigned {
				if ok, _ := signedUsable(p, sp); !ok {
					continue // the knowledge says this signature does not satisfy a Signed rule (untrusted or catalog)
				}
			}
			o.Matching = append(o.Matching, i)
			ev.Rules[i].Matches++
			cands = append(cands, cand{action: r.Action, match: r.Match, value: r.Value, idx: i + 1})
		}
		if ev.Mode == "denyAllExcept" {
			for _, e := range builtIns {
				if e.Effect.Action != nil && matches(*e.Effect.Match, e.Effect.Value, p) {
					cands = append(cands, cand{action: *e.Effect.Action, match: *e.Effect.Match, value: e.Effect.Value, builtIn: e})
				}
			}
		}
		w, ok := winner(cands, rank)
		switch {
		case ok && w.action == ActionDeny:
			o.Result = "denied"
		case ok:
			o.Result = "allowed"
		case ev.Mode == "denyAllExcept":
			o.Result = "blocked"
		default:
			o.Result = "allowed"
		}
		if ok && w.idx > 0 {
			o.By = w.idx - 1
			covers[o.By].add(p)
			if w.action == ActionAllow && p.writable && w.match != MatchHash && w.match != MatchSigned {
				writableAllow[o.By]++
			}
		} else if ok {
			o.ByBuiltIn = fmt.Sprintf("%s %s %s", actionName(w.action), MatchName[w.match], w.value)
			o.ByInternal = w.builtIn.Internal
		}
		switch o.Result {
		case "allowed":
			ev.Counts.Allowed++
			ev.Counts.AllowedStarts += p.starts
		case "denied":
			ev.Counts.Denied++
			ev.Counts.DeniedStarts += p.starts
		default:
			ev.Counts.Blocked++
			ev.Counts.BlockedStarts += p.starts
		}
		ev.Programs = append(ev.Programs, o)
	}
	for i := range rules {
		ev.Rules[i].Decides = covers[i].done()
		ev.Rules[i].Warnings = []string{}
		if n := writableAllow[i]; n > 0 {
			ev.Rules[i].Warnings = append(ev.Rules[i].Warnings,
				fmt.Sprintf("allows %d program(s) from a place users can write to: a path rule there lets users run anything they put there", n))
		}
		r := rules[i]
		if r.Action == ActionAllow && r.Match == MatchStartsWith {
			if v := strings.ToLower(strings.TrimRight(r.Value, `\`)); v == `c:\windows` || v == `c:\program files` || len(v) <= 3 {
				ev.Rules[i].Warnings = append(ev.Rules[i].Warnings, "covers a whole system folder or drive")
			}
		}
	}
	return ev
}

func (d *Data) sorted() []*prog {
	list := make([]*prog, 0, len(d.progs))
	for _, p := range d.progs {
		list = append(list, p)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].lower < list[j].lower })
	return list
}

func outcome(p *prog) Outcome {
	var c cover
	c.add(p)
	cv := c.done()
	o := Outcome{Image: p.image, Class: p.class, UserWritable: p.writable, Signer: p.signer, SignerKind: p.sigKind,
		Trusted: p.trusted, SHA256: p.sha, Unreadable: p.unenriched, Starts: p.starts, Users: cv.Users, Hosts: cv.Hosts,
		FirstSeen: p.first, LastSeen: p.last, By: -1, Matching: []int{}, Suggest: []Rule{}}
	add := func(match int, value, reason string) {
		o.Suggest = append(o.Suggest, Rule{Action: ActionAllow, Match: match, Value: value, Reason: reason})
	}
	if p.signer != "" {
		add(MatchSigned, p.signer, "all programs signed by "+p.signer)
	}
	if f, _ := ruleFolder(p); f != "" && !p.writable {
		add(MatchStartsWith, f, "everything in this folder")
	}
	add(MatchEquals, p.image, "this path only")
	if p.sha != "" {
		add(MatchHash, p.sha, "this exact file only; a new version needs a new hash")
	}
	return o
}

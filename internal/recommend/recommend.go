// Package recommend turns collected process starts into proposed Application Restrictions rules for "deny all,
// except" mode, with a reason per rule, and a review list for what no rule should cover (DESIGN.md section 6).
package recommend

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"arwatcher/internal/knowledge"
)

// Match and action values of the Console (VERIFIED, 6.9.5).
const (
	MatchContains   = 0
	MatchEquals     = 1
	MatchHash       = 2
	MatchStartsWith = 3
	MatchEndsWith   = 4
	MatchSigned     = 5
	ActionAllow     = 0
	ActionDeny      = 1
)

// MatchName is the Console's name of a match type.
var MatchName = map[int]string{0: "Contains", 1: "Equals", 2: "Hash", 3: "Starts With", 4: "Ends With", 5: "Signed"}

// start is the part of a collector start record the recommender uses.
type start struct {
	Time   string `json:"time"`
	SID    string `json:"sid"`
	User   string `json:"user"`
	Sess   uint32 `json:"session"`
	PID    uint32 `json:"pid"`
	Image  string `json:"image"`
	UNC    string `json:"unc"`
	SHA256 string `json:"sha256"`
	Sig    *struct {
		Kind     string `json:"kind"`
		SignerCN string `json:"signerCN"`
		Trusted  bool   `json:"trusted"`
	} `json:"sig"`
	Ver *struct {
		Company string `json:"company"`
		Product string `json:"product"`
	} `json:"ver"`
	Class        string `json:"class"`
	UserWritable *bool  `json:"userWritable"`
	Elevation    string `json:"elevation"`
	Enriched     bool   `json:"enriched"`
	host         string
}

// Input describes one file read.
type Input struct {
	File    string `json:"file"`
	Host    string `json:"host"`
	Version string `json:"collector"`
	Source  string `json:"source"`
	From    string `json:"from,omitempty"`
	To      string `json:"to,omitempty"`
	Starts  int    `json:"starts"`
}

// AREvent is a ProfileUnity AR event seen during the period.
type AREvent struct {
	Time string   `json:"time"`
	Host string   `json:"host"`
	ID   int      `json:"id"`
	Data []string `json:"data"`
}

// Covers says what a rule or review item stands for in the recording.
type Covers struct {
	Starts    int      `json:"starts"`
	Programs  []string `json:"programs"`
	Users     []string `json:"users"`
	Hosts     []string `json:"hosts"`
	FirstSeen string   `json:"firstSeen,omitempty"`
	LastSeen  string   `json:"lastSeen,omitempty"`
}

// Rule is one proposed AR rule.
type Rule struct {
	Seq         int      `json:"seq"`
	Action      int      `json:"action"`
	Match       int      `json:"match"`
	Value       string   `json:"value"`
	Description string   `json:"description"`
	Reason      string   `json:"reason"`
	Step        string   `json:"step"`
	Knowledge   []string `json:"knowledge,omitempty"`
	Internal    bool     `json:"internal"`
	Covers      Covers   `json:"covers"`
}

// Review is a program no rule is proposed for, with the reason and a rule an admin could add.
type Review struct {
	Image        string   `json:"image"`
	Class        string   `json:"class"`
	UserWritable bool     `json:"userWritable"`
	Signer       string   `json:"signer,omitempty"`
	Reason       string   `json:"reason"`
	Suggestion   string   `json:"suggestion,omitempty"`
	Knowledge    []string `json:"knowledge,omitempty"`
	Internal     bool     `json:"internal"`
	Covers       Covers   `json:"covers"`
}

// Covered is a program the client's own built-in rules already allow (no rule proposed).
type Covered struct {
	Image     string   `json:"image"`
	By        string   `json:"by"`
	Knowledge []string `json:"knowledge,omitempty"`
	Internal  bool     `json:"internal"`
	Starts    int      `json:"starts"`
}

// Note is a remark in the report, from the knowledge file or the run.
type Note struct {
	Text      string `json:"text"`
	Label     string `json:"label,omitempty"`
	Knowledge string `json:"knowledge,omitempty"`
	Internal  bool   `json:"internal"`
}

// Result is recommendation.json.
type Result struct {
	Tool             string    `json:"tool"`
	Version          string    `json:"version"`
	Classification   string    `json:"classification"`
	Generated        string    `json:"generated"`
	Name             string    `json:"name"`
	Source           string    `json:"source"` // proposal (recommend) or viewer (the set an admin chose)
	KnowledgeVersion string    `json:"knowledgeVersion"`
	KnowledgeFiles   []string  `json:"knowledgeFiles"`
	Unreviewed       []string  `json:"knowledgeNotReviewed,omitempty"`
	Inputs           []Input   `json:"inputs"`
	Period           [2]string `json:"period"`
	Since            string    `json:"since,omitempty"` // --since: starts and AR events before it are left out
	Counted          int       `json:"startsCounted"`
	Skipped          Skipped   `json:"startsSkipped"`
	Rules            []Rule    `json:"rules"`
	Review           []Review  `json:"review"`
	Covered          []Covered `json:"coveredByClient"`
	AREvents         []AREvent `json:"arEvents"`
	Blocked          []Blocked `json:"blockedByAR"`
	Choices          []Choice  `json:"choices"`
	Notes            []Note    `json:"notes"`
}

// Skipped counts starts left out, per reason.
type Skipped struct {
	System    int `json:"systemOrService"`
	Self      int `json:"arWatcher"`
	Excluded  int `json:"excluded"`
	Duplicate int `json:"duplicate"`
	Before    int `json:"beforeSince"` // before --since
}

// Options of a run.
type Options struct {
	Name           string
	Exclude        []string  // path prefixes left out (for example a test tool's folder)
	IncludeSession bool      // keep session 0 / non-user starts
	Since          time.Time // when set: leave out starts and AR events before it (a recording that starts again)
	Tool, Version  string
	Now            time.Time
}

type prog struct {
	image, lower, class, signer, sigKind, sha, unc string
	trusted, writable, unenriched                  bool
	shas                                           map[string]bool
	starts                                         int
	users, hosts                                   map[string]bool
	first, last                                    string
}

// Data is a recording read once; Propose and Evaluate work on it without reading the files again.
type Data struct {
	base  Result
	progs map[string]*prog
}

// Run reads the inputs (files or folders of arw-*.jsonl) and builds the recommendation.
func Run(paths []string, k *knowledge.Set, o Options) (*Result, error) {
	d, err := Read(paths, o)
	if err != nil {
		return nil, err
	}
	return d.Propose(k), nil
}

// Read reads the inputs and groups the starts per program.
func Read(paths []string, o Options) (*Data, error) {
	files, err := expand(paths)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no arw-*.jsonl files found in %s", strings.Join(paths, ", "))
	}
	r := &Result{Tool: o.Tool, Version: o.Version, Classification: "Internal - Liquidware only", Name: o.Name,
		Generated: o.Now.UTC().Format(time.RFC3339), AREvents: []AREvent{}}
	if !o.Since.IsZero() {
		r.Since = o.Since.UTC().Format(time.RFC3339)
	}
	before := func(t string) bool { return !o.Since.IsZero() && beforeTime(t, o.Since) }
	progs := map[string]*prog{}
	seen := map[string]bool{}
	for _, f := range files {
		in, err := readFile(f, func(s start) {
			key := s.host + "|" + fmt.Sprint(s.PID) + "|" + s.Time
			switch {
			case before(s.Time):
				r.Skipped.Before++
				return
			case seen[key]:
				r.Skipped.Duplicate++
				return
			case isSelf(s.Image):
				r.Skipped.Self++
				return
			case excluded(s.Image, o.Exclude):
				r.Skipped.Excluded++
				return
			case !o.IncludeSession && (s.Sess == 0 || !strings.HasPrefix(s.SID, "S-1-5-21-")):
				r.Skipped.System++
				return
			}
			seen[key] = true
			r.Counted++
			add(progs, s)
		}, func(e AREvent) {
			if !before(e.Time) {
				r.AREvents = append(r.AREvents, e)
			}
		})
		if err != nil {
			return nil, err
		}
		r.Inputs = append(r.Inputs, in)
	}
	for _, in := range r.Inputs {
		if in.From != "" && (r.Period[0] == "" || in.From < r.Period[0]) {
			r.Period[0] = in.From
		}
		if in.To > r.Period[1] {
			r.Period[1] = in.To
		}
	}
	if r.Since != "" && r.Period[0] != "" && r.Period[0] < r.Since {
		r.Period[0] = r.Since // the period shown is the part that counts
	}
	r.Blocked = blockEvents(r.AREvents, progs, o.Exclude)
	return &Data{base: *r, progs: progs}, nil
}

// beforeTime: t (as written by the collector, RFC 3339 UTC) is before since. A time that does not parse counts as
// not before, so nothing is lost silently on a format change.
func beforeTime(t string, since time.Time) bool {
	ts, err := time.Parse(time.RFC3339Nano, t)
	return err == nil && ts.Before(since)
}

// Propose builds the recommendation from the recording and the knowledge.
func (d *Data) Propose(k *knowledge.Set) *Result {
	r := d.Header(k)
	propose(r, d.progs, k)
	r.Choices = d.Choices(r, k)
	for i := range r.Choices {
		r.Choices[i].Chosen = r.Choices[i].Proposed
	}
	return r
}

// Header returns the result without rules: inputs, period, counts, AR events and the knowledge used.
func (d *Data) Header(k *knowledge.Set) *Result {
	r := d.base
	r.KnowledgeVersion, r.KnowledgeFiles, r.Unreviewed = k.Version, k.Files, k.Unreviewed()
	r.Rules, r.Review, r.Covered, r.Notes, r.Choices = []Rule{}, []Review{}, []Covered{}, []Note{}, []Choice{}
	return &r
}

func expand(paths []string) ([]string, error) {
	var out []string
	for _, p := range paths {
		fi, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		if !fi.IsDir() {
			out = append(out, p)
			continue
		}
		m, _ := filepath.Glob(filepath.Join(p, "arw-*.jsonl"))
		sub, _ := filepath.Glob(filepath.Join(p, "*", "arw-*.jsonl")) // a results share: one folder per computer
		out = append(append(out, m...), sub...)
	}
	sort.Strings(out)
	return out, nil
}

func readFile(path string, onStart func(start), onEvent func(AREvent)) (Input, error) {
	in := Input{File: filepath.Base(path)}
	f, err := os.Open(path)
	if err != nil {
		return in, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for n := 1; sc.Scan(); n++ {
		line := sc.Bytes()
		var t struct {
			T       string `json:"t"`
			Host    string `json:"host"`
			Version string `json:"version"`
			Source  string `json:"source"`
		}
		if json.Unmarshal(line, &t) != nil {
			continue // a line cut off by a crash; the rest of the file is still good
		}
		switch t.T {
		case "header":
			in.Host, in.Version, in.Source = t.Host, t.Version, t.Source
		case "start":
			var s start
			if json.Unmarshal(line, &s) != nil || s.Image == "" {
				continue
			}
			s.host = in.Host
			in.Starts++
			if in.From == "" || s.Time < in.From {
				in.From = s.Time
			}
			if s.Time > in.To {
				in.To = s.Time
			}
			onStart(s)
		case "arEvent":
			var e AREvent
			if json.Unmarshal(line, &e) == nil {
				e.Host = in.Host
				onEvent(e)
			}
		}
	}
	return in, sc.Err()
}

func isSelf(image string) bool { return strings.EqualFold(filepath.Base(image), "arwatcher.exe") }

func excluded(image string, prefixes []string) bool {
	for _, p := range prefixes {
		if p != "" && hasPrefixFold(image, p) {
			return true
		}
	}
	return false
}

func hasPrefixFold(s, p string) bool { return len(s) >= len(p) && strings.EqualFold(s[:len(p)], p) }

func add(progs map[string]*prog, s start) {
	img := s.Image
	if s.UNC != "" {
		img = s.UNC // rules on the UNC path, never on a drive letter
	}
	key := strings.ToLower(img)
	p := progs[key]
	if p == nil {
		p = &prog{image: img, lower: key, class: s.Class, users: map[string]bool{}, hosts: map[string]bool{}, shas: map[string]bool{}}
		progs[key] = p
	}
	p.starts++
	p.users[s.User] = true
	p.hosts[s.host] = true
	if p.first == "" || s.Time < p.first {
		p.first = s.Time
	}
	if s.Time > p.last {
		p.last = s.Time
	}
	if !s.Enriched {
		p.unenriched = true
		return
	}
	if s.UserWritable != nil && *s.UserWritable {
		p.writable = true
	}
	if s.SHA256 != "" {
		p.shas[s.SHA256] = true
		p.sha = s.SHA256
	}
	if s.Sig != nil {
		p.sigKind, p.signer, p.trusted = s.Sig.Kind, s.Sig.SignerCN, s.Sig.Trusted
	}
}

// matches says whether an AR rule value matches a program, as far as the recording can tell (path rules
// case-insensitive; a * spans folders).
func matches(match int, value string, p *prog) bool {
	v := strings.ToLower(value)
	switch match {
	case MatchContains:
		return globContains(p.lower, v)
	case MatchEquals:
		return p.lower == v
	case MatchHash:
		return p.shas[v]
	case MatchStartsWith:
		return globPrefix(p.lower, v)
	case MatchEndsWith:
		return strings.HasSuffix(p.lower, v)
	case MatchSigned:
		return p.signer != "" && strings.EqualFold(p.signer, value)
	}
	return false
}

func globPrefix(s, pat string) bool {
	parts := strings.Split(pat, "*")
	if !strings.HasPrefix(s, parts[0]) {
		return false
	}
	s = s[len(parts[0]):]
	for _, part := range parts[1:] {
		i := strings.Index(s, part)
		if i < 0 {
			return false
		}
		s = s[i+len(part):]
	}
	return true
}

func globContains(s, pat string) bool {
	for i := 0; i <= len(s); i++ {
		if globPrefix(s[i:], pat) {
			return true
		}
	}
	return false
}

type cover struct {
	c     Covers
	users map[string]bool
	hosts map[string]bool
}

func (c *cover) add(p *prog) {
	if c.users == nil {
		c.users, c.hosts = map[string]bool{}, map[string]bool{}
	}
	c.c.Starts += p.starts
	c.c.Programs = append(c.c.Programs, p.image)
	for u := range p.users {
		c.users[u] = true
	}
	for h := range p.hosts {
		c.hosts[h] = true
	}
	if c.c.FirstSeen == "" || p.first < c.c.FirstSeen {
		c.c.FirstSeen = p.first
	}
	if p.last > c.c.LastSeen {
		c.c.LastSeen = p.last
	}
}

func (c *cover) done() Covers {
	c.c.Users, c.c.Hosts = keys(c.users), keys(c.hosts)
	sort.Strings(c.c.Programs)
	if c.c.Programs == nil {
		c.c.Programs = []string{}
	}
	return c.c
}

func keys(m map[string]bool) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// propose applies the order of preference from DESIGN.md section 6.
func propose(r *Result, progs map[string]*prog, k *knowledge.Set) {
	list := make([]*prog, 0, len(progs))
	for _, p := range progs {
		list = append(list, p)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].lower < list[j].lower })

	var fixedAllow, proposed, deny []*pending
	byKey := map[string]*pending{}
	get := func(bucket *[]*pending, action, match int, value, step, reason string, ids []string) *pending {
		key := fmt.Sprintf("%d|%d|%s", action, match, strings.ToLower(value))
		if p := byKey[key]; p != nil {
			return p
		}
		p := &pending{rule: Rule{Action: action, Match: match, Value: value, Step: step, Reason: reason, Knowledge: ids}}
		byKey[key] = p
		*bucket = append(*bucket, p)
		return p
	}
	for _, e := range k.Of("allowRule") {
		get(&fixedAllow, ActionAllow, *e.Effect.Match, e.Effect.Value, "knowledge", e.Effect.Reason, []string{e.ID})
	}
	for _, e := range k.Of("denyRule") {
		get(&deny, ActionDeny, *e.Effect.Match, e.Effect.Value, "deny", e.Effect.Reason, []string{e.ID})
	}
	builtIns := k.Of("builtInRule")
	never := k.NeverAllow()
	sp := k.Signed()

	rank := k.Ranking()
	for _, p := range list {
		// 1-3. The fixed rules (knowledge Allow and Deny rules, the client's built-in rules) that match this program:
		// the one with the highest precedence decides.
		var cands []cand
		for _, x := range fixedAllow {
			if matches(x.rule.Match, x.rule.Value, p) {
				cands = append(cands, cand{action: ActionAllow, match: x.rule.Match, value: x.rule.Value, fixed: x})
			}
		}
		for _, x := range deny {
			if matches(x.rule.Match, x.rule.Value, p) {
				cands = append(cands, cand{action: ActionDeny, match: x.rule.Match, value: x.rule.Value, fixed: x})
			}
		}
		for _, e := range builtIns {
			if e.Effect.Action != nil && matches(*e.Effect.Match, e.Effect.Value, p) {
				cands = append(cands, cand{action: *e.Effect.Action, match: *e.Effect.Match, value: e.Effect.Value, builtIn: e})
			}
		}
		if w, ok := winner(cands, rank.Order); ok {
			switch {
			case w.action == ActionDeny:
				if w.fixed != nil {
					w.fixed.cover.add(p)
				}
				r.Review = append(r.Review, review(p, "a Deny rule blocks it ("+MatchName[w.match]+" "+w.value+")", "", w.ids(), k))
			case w.fixed != nil:
				w.fixed.cover.add(p)
			default:
				e := w.builtIn
				r.Covered = append(r.Covered, Covered{Image: p.image, Starts: p.starts, Knowledge: []string{e.ID}, Internal: e.Internal,
					By: fmt.Sprintf("client built-in rule: %s %s %s", actionName(*e.Effect.Action), MatchName[*e.Effect.Match], e.Effect.Value)})
			}
			continue
		}
		cls := p.class
		if p.writable {
			cls = "userwritable"
		}
		neverIDs := append(append([]string{}, never[cls]...), never[p.class]...)
		signedOK, signedIDs := signedUsable(p, sp)
		if p.unenriched {
			r.Review = append(r.Review, review(p, "file could not be read (gone before it was read, or on a volume without a drive letter such as a mounted package): no signer or hash known", "", nil, k))
			continue
		}
		if len(neverIDs) > 0 || p.writable {
			sug := ""
			switch {
			case signedOK:
				sug = "Allow Signed " + p.signer
			case p.sha != "":
				sug = "Allow Hash " + p.sha + " (a new version needs a new hash)"
			}
			why := "started from a place users can write to (" + cls + "); a path rule there would let users run anything they put there"
			r.Review = append(r.Review, review(p, why, sug, append(neverIDs, signedIDs...), k))
			continue
		}
		// 4. Signed on the exact signer.
		if signedOK {
			pr := get(&proposed, ActionAllow, MatchSigned, p.signer, "signed",
				"trusted signature, not in a user-writable folder: one rule per signer covers all its programs", signedIDs)
			pr.cover.add(p)
			continue
		}
		// 5. Starts With on the program's folder.
		folder, why := ruleFolder(p)
		if folder == "" {
			r.Review = append(r.Review, review(p, why, hashSuggestion(p), nil, k))
			continue
		}
		reason := "no usable signature; folder users cannot write to"
		if p.signer != "" {
			reason = "signature not usable for a Signed rule (" + signedWhy(p, sp) + "); folder users cannot write to"
		}
		pr := get(&proposed, ActionAllow, MatchStartsWith, folder, "startsWith", reason, signedIDs)
		pr.cover.add(p)
	}

	// Order: Allows first (the first rule that applies sets the mode), then the Deny rules.
	sort.SliceStable(proposed, func(i, j int) bool { return proposed[i].cover.c.Starts > proposed[j].cover.c.Starts })
	all := append(append(append([]*pending{}, fixedAllow...), proposed...), deny...)
	for i, p := range all {
		p.rule.Seq = i + 1
		p.rule.Covers = p.cover.done()
		p.rule.Internal = k.AnyInternal(p.rule.Knowledge)
		p.rule.Description = describe(p.rule)
		r.Rules = append(r.Rules, p.rule)
	}
	sort.Slice(r.Review, func(i, j int) bool { return r.Review[i].Covers.Starts > r.Review[j].Covers.Starts })
	mode := "denyAllExcept"
	if len(r.Rules) == 0 || r.Rules[0].Action != ActionAllow {
		mode = "other"
	}
	r.Source = "proposal"
	r.Notes = Notes(mode, k)
}

// cand is a fixed rule that matches a program.
type cand struct {
	action, match int
	value         string
	fixed         *pending
	builtIn       knowledge.Entry
	idx           int // 1-based index into an evaluated rule set (Evaluate); 0 otherwise
}

func (c cand) ids() []string {
	if c.fixed != nil {
		return c.fixed.rule.Knowledge
	}
	return []string{c.builtIn.ID}
}

// winner picks the rule that decides when several match: by the match ranking from the knowledge file (when there
// is one), then the longer value, then Deny over Allow.
func winner(cs []cand, order []int) (cand, bool) {
	if len(cs) == 0 {
		return cand{}, false
	}
	pos := func(m int) int {
		for i, x := range order {
			if x == m {
				return i
			}
		}
		return len(order)
	}
	sort.SliceStable(cs, func(i, j int) bool {
		a, b := cs[i], cs[j]
		if pa, pb := pos(a.match), pos(b.match); pa != pb {
			return pa < pb
		}
		if len(a.value) != len(b.value) {
			return len(a.value) > len(b.value)
		}
		return a.action == ActionDeny && b.action != ActionDeny
	})
	return cs[0], true
}

type pending struct {
	rule  Rule
	cover cover
}

func firstPending(list []*pending, p *prog) *pending {
	for _, x := range list {
		if matches(x.rule.Match, x.rule.Value, p) {
			return x
		}
	}
	return nil
}

func signedUsable(p *prog, sp knowledge.SignedPolicy) (bool, []string) {
	if p.signer == "" {
		return false, nil
	}
	if sp.RequireTrusted && !p.trusted {
		return false, sp.IDs
	}
	if p.sigKind == "catalog" && sp.CatalogAccepted != nil && !*sp.CatalogAccepted {
		return false, sp.IDs
	}
	return true, sp.IDs
}

func signedWhy(p *prog, sp knowledge.SignedPolicy) string {
	if sp.RequireTrusted && !p.trusted {
		return "chain not trusted"
	}
	if p.sigKind == "catalog" {
		return "catalog signature"
	}
	return "not usable"
}

// ruleFolder picks the folder for a Starts With rule: the product folder under Program Files, the program's own
// folder elsewhere. Never Windows as a whole.
func ruleFolder(p *prog) (string, string) {
	dir := p.image[:strings.LastIndex(p.image, `\`)+1]
	switch p.class {
	case "programfiles":
		parts := strings.Split(dir, `\`)
		// C:\Program Files\Vendor\  or  C:\Program Files (x86)\Vendor\
		n := 3
		if len(parts) > 2 && (strings.EqualFold(parts[2], "WindowsApps") || strings.EqualFold(parts[2], "Common Files")) {
			n = 4 // one package or one vendor below a shared folder
		}
		if len(parts) >= n+1 {
			return strings.Join(parts[:n], `\`) + `\`, ""
		}
		return "", "program directly in Program Files: a Starts With there would cover every program"
	case "windows":
		if strings.EqualFold(dir, `C:\Windows\`) {
			return "", "program directly in the Windows folder: a Starts With there would cover all of Windows"
		}
	}
	if strings.Count(dir, `\`) < 2 {
		return "", "program at the root of a drive"
	}
	return dir, ""
}

func hashSuggestion(p *prog) string {
	if p.sha == "" {
		return ""
	}
	return "Allow Hash " + p.sha
}

func review(p *prog, why, sug string, ids []string, k *knowledge.Set) Review {
	var c cover
	c.add(p)
	return Review{Image: p.image, Class: p.class, UserWritable: p.writable, Signer: p.signer, Reason: why, Suggestion: sug,
		Knowledge: ids, Internal: k.AnyInternal(ids), Covers: c.done()}
}

func actionName(a int) string {
	if a == ActionDeny {
		return "Deny"
	}
	return "Allow"
}

func describe(r Rule) string {
	d := fmt.Sprintf("ARW: %s %s %s", actionName(r.Action), MatchName[r.Match], r.Value)
	if n := len(r.Covers.Programs); n > 0 {
		d += fmt.Sprintf(" (%d programs, %d starts)", n, r.Covers.Starts)
	}
	return d
}

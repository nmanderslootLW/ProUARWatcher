// Package report writes report.html: one file, inline CSS, nothing loaded from outside (Sparks §3), dates in ISO 8601
// UTC (Sparks §2). No severity assessment of anything found.
package report

import (
	"bytes"
	"html/template"
	"strings"

	"arwatcher/internal/recommend"
)

var funcs = template.FuncMap{
	"match": func(m int) string { return recommend.MatchName[m] },
	"action": func(a int) string {
		if a == recommend.ActionDeny {
			return "Deny"
		}
		return "Allow"
	},
	"join": strings.Join,
	"short": func(t string) string {
		if len(t) >= 19 {
			return t[:10] + " " + t[11:16]
		}
		return t
	},
	"more": func(l []string, n int) []string {
		if len(l) > n {
			return l[:n]
		}
		return l
	},
	"extra": func(l []string, n int) int {
		if len(l) > n {
			return len(l) - n
		}
		return 0
	},
}

var page = template.Must(template.New("r").Funcs(funcs).Parse(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>AR Watcher {{if eq .Source "viewer"}}rule set{{else}}recommendation{{end}} {{.Name}}</title>
<style>
:root{--bg:#f6f7f9;--card:#fff;--ink:#1d2330;--muted:#5d6675;--line:#dde1e7;--accent:#0b6e99;--allow:#1f7a3d;--deny:#a3302b;--int:#7a4b00;--intbg:#fff3d6}
@media (prefers-color-scheme:dark){:root{--bg:#14171c;--card:#1d2128;--ink:#e6e9ee;--muted:#9aa3b2;--line:#323844;--accent:#5bb5e0;--allow:#5cc07d;--deny:#e57b74;--int:#f0c36a;--intbg:#3a2f17}}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--ink);font:14px/1.5 "Segoe UI",system-ui,sans-serif}
main{max-width:1200px;margin:0 auto;padding:24px 16px 64px}h1{font-size:22px;margin:0 0 4px}h2{font-size:17px;margin:32px 0 8px}
.sub{color:var(--muted)}.tag{display:inline-block;padding:1px 8px;border-radius:10px;font-size:12px;border:1px solid var(--line)}
.int{background:var(--intbg);color:var(--int);border-color:var(--int)}
.cards{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:10px;margin:16px 0}
.card{background:var(--card);border:1px solid var(--line);border-radius:8px;padding:10px 12px}.card b{display:block;font-size:22px}
.box{background:var(--card);border:1px solid var(--line);border-radius:8px;padding:12px 16px}
.wrap{overflow-x:auto;background:var(--card);border:1px solid var(--line);border-radius:8px}
table{border-collapse:collapse;width:100%}th,td{text-align:left;vertical-align:top;padding:6px 10px;border-bottom:1px solid var(--line)}
th{font-size:12px;color:var(--muted);font-weight:600;white-space:nowrap}td.v{font-family:Consolas,monospace;font-size:13px;word-break:break-all}
.allow{color:var(--allow);font-weight:600}.deny{color:var(--deny);font-weight:600}
details summary{cursor:pointer;color:var(--accent)}ul.p{margin:4px 0 0;padding-left:18px;font-family:Consolas,monospace;font-size:12px;word-break:break-all}
.small{font-size:12px;color:var(--muted)}
</style></head><body><main>
<h1>AR Watcher {{if eq .Source "viewer"}}rule set{{else}}recommendation{{end}}: {{.Name}}</h1>
<div class="sub">{{.Tool}} {{.Version}} · <span class="tag int">Internal - Liquidware only</span> · generated {{short .Generated}} UTC ·
recorded {{short (index .Period 0)}} to {{short (index .Period 1)}} UTC{{if .Since}} (since {{short .Since}} UTC){{end}}</div>
<div class="cards">
<div class="card"><b>{{len .Rules}}</b>{{if eq .Source "viewer"}}rules{{else}}proposed rules{{end}}</div>
<div class="card"><b>{{len .Review}}</b>programs to review</div>
<div class="card"><b>{{len .Covered}}</b>allowed by the client itself</div>
<div class="card"><b>{{.Counted}}</b>user starts counted</div>
<div class="card"><b>{{len .Inputs}}</b>files read</div>
</div>
<div class="box"><b>How to read this.</b> A read-only copy for people without the tool; the rules are composed and
changed in the AR Watcher viewer (<code>arwatcher-viewer.exe</code>). {{if eq .Source "viewer"}}These are the rules an
admin chose in the viewer{{else}}These rules are the proposal{{end}} for "deny all, except": the list starts with an Allow
rule, and the first rule that applies to a user sets the mode, so the order matters. Every rule says why it was chosen.
Programs no rule should cover by its location (places users can write to) are listed under <i>Review</i> with a rule
you could add for that one program. The Console configuration <code>Configuration-ARWatcher-{{.Name}}.json</code> holds
the same rules, with no configuration filter: set the filter in the Console before deploying, and try it on a test
user first.{{if .Unreviewed}} <span class="tag int">Internal</span> marks rules and remarks that rest on lab knowledge not
yet cleared by product management.{{end}}</div>

<h2>{{if eq .Source "viewer"}}Rules{{else}}Proposed rules{{end}}</h2>
<div class="wrap"><table><tr><th>#</th><th>Action</th><th>Match</th><th>Value</th><th>Why</th><th>Covers</th></tr>
{{range .Rules}}<tr><td>{{.Seq}}</td><td class="{{if eq .Action 1}}deny{{else}}allow{{end}}">{{action .Action}}</td>
<td>{{match .Match}}</td><td class="v">{{.Value}}</td>
<td>{{.Reason}}{{if .Internal}} <span class="tag int">Internal</span>{{end}}</td>
<td>{{if .Covers.Programs}}<details><summary>{{len .Covers.Programs}} programs, {{.Covers.Starts}} starts</summary>
<ul class="p">{{range .Covers.Programs}}<li>{{.}}</li>{{end}}</ul><div class="small">users: {{join .Covers.Users ", "}} · last {{short .Covers.LastSeen}}</div></details>
{{else}}<span class="small">not seen in the recording</span>{{end}}</td></tr>
{{end}}</table></div>

{{if .Choices}}<h2>Choices</h2>
<p class="small">Programs that can be allowed in more than one way, per signer (or folder). The way in the rules above
is marked <b>chosen</b>; the others are what could be used instead.</p>
<div class="wrap"><table><tr><th>Group</th><th>Programs</th><th>Ways to allow them</th></tr>
{{range .Choices}}{{$c := .}}<tr><td>{{.Group}}</td><td><details><summary>{{len .Programs}} programs, {{.Starts}} starts</summary>
<ul class="p">{{range .Programs}}<li>{{.}}</li>{{end}}</ul></details></td><td>
{{range .Options}}<div>{{if eq .Kind $c.Chosen}}<b>{{.Label}}: chosen</b>{{else}}{{.Label}}{{end}}{{if eq .Kind $c.Proposed}} <span class="tag">proposal</span>{{end}}
<span class="small">{{if .Unavailable}}not possible: {{.Unavailable}}{{else}}{{.Note}}{{end}}</span></div>{{end}}
{{if not .Chosen}}<div class="small">None of these ways is complete in the rules above.</div>{{end}}</td></tr>
{{end}}</table></div>{{end}}

<h2>Review</h2>
<p class="small">{{if eq .Source "viewer"}}Programs the set does not allow.{{else}}Programs no rule is proposed for.{{end}} Add the suggested rule only for programs that are meant to run.</p>
<div class="wrap"><table><tr><th>Program</th><th>Place</th><th>Signer</th><th>Why no rule</th><th>Rule you could add</th><th>Starts</th><th>Users</th></tr>
{{range .Review}}<tr><td class="v">{{.Image}}</td><td>{{.Class}}{{if .UserWritable}}, user-writable{{end}}</td><td>{{.Signer}}</td>
<td>{{.Reason}}{{if .Internal}} <span class="tag int">Internal</span>{{end}}</td><td class="v">{{.Suggestion}}</td>
<td>{{.Covers.Starts}}</td><td>{{join (more .Covers.Users 3) ", "}}{{with extra .Covers.Users 3}} +{{.}}{{end}}</td></tr>
{{else}}<tr><td colspan="7" class="small">Nothing to review.</td></tr>{{end}}</table></div>

{{if .Covered}}<h2>Allowed by the client's own rules</h2>
<details><summary>{{len .Covered}} programs need no rule</summary><div class="wrap"><table><tr><th>Program</th><th>By</th><th>Starts</th></tr>
{{range .Covered}}<tr><td class="v">{{.Image}}</td><td>{{.By}}{{if .Internal}} <span class="tag int">Internal</span>{{end}}</td><td>{{.Starts}}</td></tr>{{end}}
</table></div></details>{{end}}

{{if .Blocked}}<h2>Blocked by Application Restrictions during the recording</h2>
<div class="wrap"><table><tr><th>Program</th><th>Blocked</th><th>Events</th><th>Last (UTC)</th><th>Computers</th></tr>
{{range .Blocked}}<tr><td class="v">{{.Image}}{{if not .Linked}} <span class="small">(start not recorded)</span>{{end}}</td><td>{{.Events}}×</td>
<td>{{range $i, $id := .IDs}}{{if $i}}, {{end}}{{$id}}{{end}}</td><td>{{short .Last}}</td><td>{{join .Hosts ", "}}</td></tr>{{end}}</table></div>
<p class="small">What the rules above do to each of them is in the review list (blocked, denied or kept blocked) or in the rule that covers it.</p>{{end}}

<h2>Application Restrictions events during the recording</h2>
{{if .AREvents}}<div class="wrap"><table><tr><th>Time (UTC)</th><th>Computer</th><th>Event</th><th>Data</th></tr>
{{range .AREvents}}<tr><td>{{short .Time}}</td><td>{{.Host}}</td><td>{{.ID}}</td><td class="v">{{join .Data " · "}}</td></tr>{{end}}</table></div>
{{else}}<p class="small">None seen (events 5002, 5003, 5004).</p>{{end}}

{{if .Notes}}<h2>Notes</h2><div class="box"><ul>{{range .Notes}}<li>{{.Text}}{{if .Internal}} <span class="tag int">Internal</span>{{end}}{{if .Label}} <span class="tag">{{.Label}}</span>{{end}}</li>{{end}}</ul></div>{{end}}

<h2>What was read</h2>
<div class="wrap"><table><tr><th>File</th><th>Computer</th><th>Collector</th><th>From</th><th>To</th><th>Starts</th></tr>
{{range .Inputs}}<tr><td class="v">{{.File}}</td><td>{{.Host}}</td><td>{{.Version}}</td><td>{{short .From}}</td><td>{{short .To}}</td><td>{{.Starts}}</td></tr>{{end}}</table></div>
<p class="small">Left out: {{.Skipped.System}} starts by the system or services (session 0), {{.Skipped.Self}} by AR Watcher itself,
{{.Skipped.Excluded}} excluded by path, {{.Skipped.Duplicate}} duplicates{{if .Since}}, {{.Skipped.Before}} before {{short .Since}} UTC (--since){{end}}. Knowledge {{.KnowledgeVersion}}.
{{if .Unreviewed}}Knowledge not yet reviewed: {{len .Unreviewed}} entries.{{end}}</p>
</main></body></html>
`))

// Build renders the report.
func Build(r *recommend.Result) ([]byte, error) {
	var b bytes.Buffer
	err := page.Execute(&b, r)
	return b.Bytes(), err
}

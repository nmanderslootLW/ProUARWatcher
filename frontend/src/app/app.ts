import { Component, computed, inject, OnInit, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { HttpErrorResponse } from '@angular/common/http';
import { MessageService } from 'primeng/api';
import { ButtonModule } from 'primeng/button';
import { InputTextModule } from 'primeng/inputtext';
import { MessageModule } from 'primeng/message';
import { SelectModule } from 'primeng/select';
import { SelectButtonModule } from 'primeng/selectbutton';
import { TableModule } from 'primeng/table';
import { TabsModule } from 'primeng/tabs';
import { TagModule } from 'primeng/tag';
import { ToastModule } from 'primeng/toast';
import { ToggleSwitchModule } from 'primeng/toggleswitch';
import { TooltipModule } from 'primeng/tooltip';
import { TreeModule } from 'primeng/tree';
import { TreeNode } from 'primeng/api';
import { Api, Choice, ChoiceOption, Outcome, Rule, State } from './core/api';
import { allItems, buildPathTree, PathTreeNode } from './core/path-tree';
import { ThemeService } from './core/theme.service';

type Filter = 'all' | 'allowed' | 'denied' | 'blocked' | 'writable' | 'client' | 'new';

/** What the viewer showed just before Refresh: starts per program and block events per program (lower case path). */
interface Before {
  at: string;
  starts: Map<string, number>;
  blocks: Map<string, number>;
}

/** One entry of the Folders tab: a program (recorded, or only seen in a block event), or a Starts With rule on a folder. */
interface FolderItem {
  kind: 'program' | 'rule';
  image: string; // program path, or the rule's value
  o?: Outcome;
  blocks?: number;
  rule?: number; // index in the rule list
  folder?: string; // the rule's folder, lower case, no trailing backslash
}

/** What a folder node shows: counts for everything below it. */
interface FolderData {
  allowed: number;
  blocked: number;
  denied: number;
  arBlocks: number;
  writable: boolean;
  isNew: boolean;
  rules: number[];
}

/** Path segments; a UNC path keeps \\server as its first segment. */
function folderSegments(p: string): string[] {
  const unc = p.startsWith('\\\\');
  const parts = p.split('\\').filter(Boolean);
  if (unc && parts.length) parts[0] = '\\\\' + parts[0];
  return parts;
}

/** The folder of a Starts With rule that is switched on and names a plain folder (no variables or wildcards). */
function folderRuleKey(r: Rule): string | null {
  if (!r.on || r.match !== 3 || !r.value.endsWith('\\') || /[%*?]/.test(r.value)) return null;
  if (!/^([a-z]:\\|\\\\)/i.test(r.value)) return null;
  return folderSegments(r.value).join('\\').toLowerCase();
}

@Component({
  selector: 'arw-root',
  imports: [
    FormsModule, ButtonModule, InputTextModule, MessageModule, SelectModule, SelectButtonModule, TableModule,
    TabsModule, TagModule, ToastModule, ToggleSwitchModule, TooltipModule, TreeModule,
  ],
  templateUrl: './app.html',
  styleUrl: './app.css',
})
export class App implements OnInit {
  private api = inject(Api);
  private toast = inject(MessageService);
  readonly theme = inject(ThemeService);

  readonly state = signal<State | null>(null);
  readonly rules = signal<Rule[]>([]);
  readonly error = signal('');
  readonly busy = signal(false);
  readonly tabSig = signal('rules');
  get tab(): string { return this.tabSig(); }
  set tab(v: string) { this.tabSig.set(v); }
  readonly filterSig = signal<Filter>('all');
  get filter(): Filter { return this.filterSig(); }
  set filter(v: Filter) { this.filterSig.set(v); }
  readonly searchSig = signal('');
  get search(): string { return this.searchSig(); }
  set search(v: string) { this.searchSig.set(v); }

  readonly actions = [{ label: 'Allow', value: 0 }, { label: 'Deny', value: 1 }];
  readonly matches = [
    { label: 'Signed', value: 5 }, { label: 'Hash', value: 2 }, { label: 'Equals', value: 1 },
    { label: 'Starts With', value: 3 }, { label: 'Ends With', value: 4 }, { label: 'Contains', value: 0 },
  ];
  readonly filters = [
    { label: 'All', value: 'all' }, { label: 'Allowed', value: 'allowed' }, { label: 'Blocked', value: 'blocked' },
    { label: 'Denied', value: 'denied' }, { label: 'User-writable', value: 'writable' },
    { label: 'By the client', value: 'client' },
    { label: 'New since Refresh', value: 'new' },
  ];

  /** Set when Refresh is pressed; the comparison below shows what came in since. */
  readonly before = signal<Before | null>(null);

  /** Per program (lower case path): new since Refresh, or how many more starts or blocks. */
  readonly news = computed(() => {
    const b = this.before();
    const s = this.state();
    const out = { programs: new Map<string, { isNew: boolean; more: number }>(), blocks: new Map<string, { isNew: boolean; more: number }>(),
      newPrograms: 0, moreStarts: 0, newBlocks: 0, moreBlocks: 0 };
    if (!b || !s) return out;
    for (const o of s.evaluation.programs) {
      const k = o.image.toLowerCase();
      const was = b.starts.get(k);
      if (was === undefined) {
        out.programs.set(k, { isNew: true, more: o.starts });
        out.newPrograms++;
        out.moreStarts += o.starts;
      } else if (o.starts > was) {
        out.programs.set(k, { isNew: false, more: o.starts - was });
        out.moreStarts += o.starts - was;
      }
    }
    for (const x of s.recording.blockedByAR ?? []) {
      const k = x.image.toLowerCase();
      const was = b.blocks.get(k);
      if (was === undefined) {
        out.blocks.set(k, { isNew: true, more: x.events });
        out.newBlocks++;
        out.moreBlocks += x.events;
      } else if (x.events > was) {
        out.blocks.set(k, { isNew: false, more: x.events - was });
        out.moreBlocks += x.events - was;
      }
    }
    return out;
  });

  newOf(image: string): { isNew: boolean; more: number } | undefined {
    return this.news().programs.get(image.toLowerCase());
  }

  newBlockOf(image: string): { isNew: boolean; more: number } | undefined {
    return this.news().blocks.get(image.toLowerCase());
  }

  newsText(): string {
    const n = this.news();
    const parts: string[] = [];
    if (n.newPrograms) parts.push(`${n.newPrograms} new program(s)`);
    if (n.moreStarts) parts.push(`${n.moreStarts} more start(s)`);
    if (n.newBlocks) parts.push(`${n.newBlocks} newly blocked program(s)`);
    if (n.moreBlocks) parts.push(`${n.moreBlocks} more block event(s)`);
    return parts.length ? parts.join(', ') : 'nothing new';
  }

  showNew(): void {
    this.filter = 'new';
    this.tab = 'programs';
  }

  readonly ev = computed(() => this.state()?.evaluation);
  readonly onCount = computed(() => (this.state()?.rules ?? []).filter((r) => r.on).length);
  readonly modeText = computed(() => {
    switch (this.ev()?.mode) {
      case 'denyAllExcept': return 'Deny all, except';
      case 'allowAllExcept': return 'Allow all, except';
      default: return 'No rules on';
    }
  });

  private timer: ReturnType<typeof setTimeout> | undefined;

  ngOnInit(): void {
    this.api.state().subscribe({ next: (s) => this.take(s), error: (e) => this.fail(e) });
  }

  /** keepLocal: after an edit, keep the rows being edited (focus, typing) and only take the ids of new rules. */
  private take(s: State, keepLocal = false, reload = false): void {
    this.state.set(s);
    const local = this.rules();
    if (keepLocal && local.length === s.rules.length) {
      local.forEach((r, i) => (r.id ||= s.rules[i].id));
    } else {
      this.rules.set(s.rules.map((r) => ({ ...r })));
    }
    this.error.set('');
    this.busy.set(false);
    if (reload) {
      // what came in leads; the server's line (how far the recording goes) is the detail
      const n = this.news();
      const any = n.programs.size > 0 || n.blocks.size > 0;
      this.toast.add({ severity: any ? 'info' : 'secondary', summary: 'Refresh: ' + this.newsText(), detail: s.message ?? '', life: any ? 10000 : 5000 });
    } else if (s.message) {
      this.toast.add({ severity: 'success', summary: s.message, detail: (s.files ?? (s.saved ? [s.saved] : [])).join('\n'), life: 6000 });
    }
  }

  private fail(e: unknown): void {
    this.busy.set(false);
    const msg = e instanceof HttpErrorResponse ? e.error?.error ?? e.message : String(e);
    this.error.set(msg);
    this.toast.add({ severity: 'error', summary: 'Not done', detail: msg, life: 8000 });
  }

  matchName(m: number): string {
    return this.state()?.matchNames[String(m)] ?? String(m);
  }

  /** Send the rule set; text edits wait a moment so typing does not send every key. */
  changed(wait = 0): void {
    clearTimeout(this.timer);
    this.timer = setTimeout(() => {
      const rules = this.rules();
      if (rules.some((r) => !r.value.trim())) return; // a new rule waits for its value
      this.busy.set(true);
      this.api.putRules(rules).subscribe({ next: (s) => this.take(s, true), error: (e) => this.fail(e) });
    }, wait);
  }

  reorder(): void {
    this.rules.set([...this.rules()]);
    this.changed();
  }

  move(i: number, d: number): void {
    const l = [...this.rules()];
    const j = i + d;
    if (j < 0 || j >= l.length) return;
    [l[i], l[j]] = [l[j], l[i]];
    this.rules.set(l);
    this.changed();
  }

  remove(i: number): void {
    this.rules.set(this.rules().filter((_, k) => k !== i));
    this.changed();
  }

  addEmpty(): void {
    this.rules.set([...this.rules(), { id: '', on: true, action: 0, match: 3, value: '', reason: 'added by hand', origin: 'manual', internal: false }]);
    this.tab = 'rules';
  }

  addRule(action: number, match: number, value: string, reason: string, origin = 'program'): void {
    const l = this.rules();
    const dup = l.findIndex((r) => r.action === action && r.match === match && r.value.toLowerCase() === value.toLowerCase());
    if (dup >= 0) {
      if (!l[dup].on) {
        l[dup].on = true;
        this.changed();
      }
      this.toast.add({ severity: 'info', summary: 'Already in the set as rule ' + (dup + 1), life: 3000 });
      return;
    }
    const r: Rule = { id: '', on: true, action, match, value, reason, origin, internal: false };
    // An Allow goes after the last Allow (before the Deny rules), so the list keeps starting with an Allow.
    let at = l.length;
    if (action === 0) {
      const lastAllow = l.map((x) => x.action).lastIndexOf(0);
      at = lastAllow + 1;
    }
    this.rules.set([...l.slice(0, at), r, ...l.slice(at)]);
    this.changed();
    this.toast.add({ severity: 'success', summary: `Rule ${at + 1} added`, detail: `${action ? 'Deny' : 'Allow'} ${this.matchName(match)} ${value}`, life: 3000 });
  }

  /** Per program, the rules that would cover it (from Go), plus a Deny on its path. */
  readonly ruleOptions = computed(() => {
    const m = new Map<string, { label: string; value: number }[]>();
    for (const o of this.ev()?.programs ?? []) {
      m.set(o.image, [
        ...o.suggest.map((s, i) => ({ label: `Allow ${this.matchName(s.match)} ${this.short(s.value)}`, value: i })),
        { label: 'Deny this path (Equals)', value: -1 },
      ]);
    }
    return m;
  });

  pick(o: Outcome, v: number | null): void {
    if (v === null || v === undefined) return;
    if (v < 0) this.addRule(1, 1, o.image, 'denied by hand');
    else this.addRule(0, o.suggest[v].match, o.suggest[v].value, o.suggest[v].reason);
  }

  private key(match: number, value: string): string {
    return match + '|' + value.toLowerCase();
  }

  /** Per choice group the option whose rules are all on in the current list ('' when none or mixed). */
  readonly chosen = computed(() => {
    const on = new Set(this.rules().filter((r) => r.on && r.action === 0).map((r) => this.key(r.match, r.value)));
    const m = new Map<string, string>();
    for (const c of this.state()?.choices ?? []) {
      const o = c.options.find((x) => !x.unavailable && x.rules.length && x.rules.every((r) => on.has(this.key(r.match, r.value))));
      m.set(c.group, o?.kind ?? '');
    }
    return m;
  });

  choiceButtons(c: Choice): { label: string; value: string; disabled: boolean; tip: string }[] {
    return c.options.map((o) => ({ label: o.label, value: o.kind, disabled: !!o.unavailable, tip: o.unavailable || o.note }));
  }

  /** Per option of a group: its rules with on/off as they are now in the list (for the greyed view). */
  optionRules(o: ChoiceOption): { value: string; match: number; on: boolean }[] {
    const on = new Set(this.rules().filter((r) => r.on).map((r) => this.key(r.match, r.value)));
    return o.rules.map((r) => ({ value: r.value, match: r.match, on: on.has(this.key(r.match, r.value)) }));
  }

  /**
   * Switch a group to one option: its rules go on, the rules of the other options of the group go off. Rules of an
   * option not yet in the list are added (off when not chosen), next to the group's other rules, so every way to
   * allow the group stays visible, greyed out when not chosen.
   */
  choose(c: Choice, kind: string | null): void {
    if (!kind) return;
    const l = [...this.rules()];
    for (const o of c.options) {
      if (o.unavailable) continue;
      for (const r of o.rules) {
        let i = l.findIndex((x) => x.action === r.action && this.key(x.match, x.value) === this.key(r.match, r.value));
        if (i < 0) {
          const last = l.map((x) => x.group).lastIndexOf(c.group);
          const at = last >= 0 ? last + 1 : l.map((x) => x.action).lastIndexOf(0) + 1;
          l.splice(at, 0, { id: '', on: false, action: r.action, match: r.match, value: r.value, reason: r.reason, origin: 'choice',
            step: r.step, knowledge: r.knowledge, internal: r.internal, group: c.group, choice: o.kind });
          i = at;
        }
        l[i] = { ...l[i], on: o.kind === kind, group: l[i].group || c.group, choice: l[i].choice || o.kind };
      }
    }
    this.rules.set(l);
    this.changed();
    const o = c.options.find((x) => x.kind === kind);
    this.toast.add({ severity: 'success', summary: `${c.group}: ${o?.label}`, detail: 'The rules of the other options are switched off.', life: 3000 });
  }

  /** Blocked by AR: each blocked program with what the current set does to it (when its start was recorded). */
  readonly blocked = computed(() => {
    const s = this.state();
    if (!s) return [];
    const by = new Map((s.evaluation.programs ?? []).map((o) => [o.image.toLowerCase(), o]));
    const kept = new Set((s.kept ?? []).map((k) => k.toLowerCase()));
    return (s.recording.blockedByAR ?? []).map((b) => ({ ...b, o: by.get(b.image.toLowerCase()), kept: kept.has(b.image.toLowerCase()) }));
  });

  /** Rule choices for a blocked program; one whose start was not recorded gets Equals and, when known, Hash. */
  readonly blockedOptions = computed(() => {
    const m = new Map<string, { label: string; value: number }[]>();
    const opts = this.ruleOptions();
    for (const b of this.blocked()) {
      if (b.o) {
        m.set(b.image, opts.get(b.o.image) ?? []);
        continue;
      }
      const l = [{ label: `Allow Equals ${this.short(b.image)}`, value: -10 }];
      if (b.hash) l.push({ label: `Allow Hash ${this.short(b.hash)}`, value: -11 });
      m.set(b.image, l);
    }
    return m;
  });

  pickBlocked(b: { image: string; hash?: string; o?: Outcome }, v: number | null): void {
    if (v === null || v === undefined) return;
    if (b.o) return this.pick(b.o, v);
    if (v === -10) this.addRule(0, 1, b.image, 'blocked by AR; allowed by hand (start not recorded)', 'blocked');
    if (v === -11 && b.hash) this.addRule(0, 2, b.hash, 'blocked by AR; allowed by hand on its hash: ' + b.image, 'blocked');
  }

  keep(image: string, on: boolean): void {
    const s = this.state();
    if (!s) return;
    const l = (s.kept ?? []).filter((k) => k.toLowerCase() !== image.toLowerCase());
    if (on) l.push(image);
    this.busy.set(true);
    this.api.putKept(l).subscribe({ next: (st) => this.take(st, true), error: (e) => this.fail(e) });
  }

  short(v: string): string {
    return v.length > 64 ? v.slice(0, 30) + '…' + v.slice(-30) : v;
  }

  /** A computed, not a method: the table gets a new array only when the filter, the search or the evaluation changes. */
  readonly programs = computed((): Outcome[] => {
    const ev = this.ev();
    if (!ev) return [];
    const q = this.search.trim().toLowerCase();
    return ev.programs.filter((o) => {
      if (this.filter === 'new') {
        if (!this.news().programs.has(o.image.toLowerCase())) return false;
      } else if (this.filter === 'writable' ? !o.userWritable : this.filter === 'client' ? !o.byBuiltIn : this.filter !== 'all' && o.result !== this.filter) return false;
      return !q || o.image.toLowerCase().includes(q) || (o.signer ?? '').toLowerCase().includes(q) || o.users.some((u) => u.toLowerCase().includes(q));
    });
  });

  // ---- Folders tab: the recorded programs and the folder rules in one tree (idea from the ProfileUnity Visualizer)

  readonly folderSearchSig = signal('');
  get folderSearch(): string { return this.folderSearchSig(); }
  set folderSearch(v: string) { this.folderSearchSig.set(v); }
  readonly folderExpandAllSig = signal(false);
  get folderExpandAll(): boolean { return this.folderExpandAllSig(); }
  set folderExpandAll(v: boolean) { this.folderExpandAllSig.set(v); }
  readonly folderProblemsSig = signal(false);
  get folderProblems(): boolean { return this.folderProblemsSig(); }
  set folderProblems(v: boolean) { this.folderProblemsSig.set(v); }
  readonly folderExpanded = signal<Record<string, boolean>>({});
  readonly folderKey = signal<string | null>(null);

  /** Programs (recorded or only seen in a block event) and Starts With rules, each placed in its folder. */
  private readonly folderItems = computed((): FolderItem[] => {
    const s = this.state();
    if (!s) return [];
    const blocks = new Map((s.recording.blockedByAR ?? []).map((b) => [b.image.toLowerCase(), b.events]));
    const items: FolderItem[] = s.evaluation.programs.map((o) => ({ kind: 'program', image: o.image, o, blocks: blocks.get(o.image.toLowerCase()) ?? 0 }));
    const recorded = new Set(items.map((i) => i.image.toLowerCase()));
    for (const b of s.recording.blockedByAR ?? []) {
      if (!recorded.has(b.image.toLowerCase())) items.push({ kind: 'program', image: b.image, blocks: b.events });
    }
    s.rules.forEach((r, i) => {
      const f = folderRuleKey(r);
      if (f) items.push({ kind: 'rule', image: r.value, rule: i, folder: f });
    });
    return items;
  });

  private readonly folderTree = computed(() => {
    const rows = this.folderShown();
    // a rule's own folder gets the rule; a program's folder is its path without the file name
    return buildPathTree(rows, (it) => {
      const parts = folderSegments(it.image);
      return it.kind === 'rule' ? parts : parts.slice(0, -1);
    });
  });

  /** The items the search and "only blocked or denied" leave; folder rules only show without either. */
  private readonly folderShown = computed((): FolderItem[] => {
    const q = this.folderSearch.trim().toLowerCase();
    const only = this.folderProblems;
    return this.folderItems().filter((it) => {
      if (it.kind === 'rule') return !q && !only;
      if (only && !((it.blocks ?? 0) > 0 ||(it.o && it.o.result !== 'allowed'))) return false;
      return !q || it.image.toLowerCase().includes(q) || (it.o?.signer ?? '').toLowerCase().includes(q);
    });
  });

  readonly folderNodes = computed((): TreeNode[] => {
    const exp = this.folderExpanded();
    const auto = this.folderExpandAll || !!this.folderSearch.trim() || this.folderProblems;
    const news = this.news().programs;
    const newBlocks = this.news().blocks;
    const walk = (map: Map<string, PathTreeNode<FolderItem>>, parent: string, depth: number): TreeNode[] =>
      [...map.values()]
        .sort((a, b) => a.displaySegment.localeCompare(b.displaySegment))
        .map((n) => {
          const key = (parent ? parent + '\\' : '') + n.displaySegment.toLowerCase();
          const all = allItems(n);
          const progs = all.filter((i) => i.kind === 'program');
          const data: FolderData = {
            allowed: progs.filter((i) => i.o?.result === 'allowed').length,
            blocked: progs.filter((i) => i.o?.result === 'blocked').length,
            denied: progs.filter((i) => i.o?.result === 'denied').length,
            arBlocks: progs.reduce((t, i) => t + (i.blocks ?? 0), 0),
            writable: n.ownItems.some((i) => i.o?.userWritable),
            isNew: progs.some((i) => news.has(i.image.toLowerCase()) || newBlocks.has(i.image.toLowerCase())),
            rules: n.ownItems.filter((i) => i.kind === 'rule').map((i) => i.rule!),
          };
          return {
            key,
            label: n.displaySegment,
            data,
            icon: 'pi pi-folder',
            expanded: auto || depth === 0 || !!exp[key],
            leaf: n.children.size === 0,
            children: n.children.size ? walk(n.children, key, depth + 1) : undefined,
          };
        });
    return walk(this.folderTree(), '', 0);
  });

  readonly folderSelection = computed((): TreeNode | null => {
    const k = this.folderKey();
    if (!k) return null;
    const find = (l: TreeNode[]): TreeNode | null => {
      for (const n of l) {
        if (n.key === k) return n;
        const f = n.children ? find(n.children) : null;
        if (f) return f;
      }
      return null;
    };
    return find(this.folderNodes());
  });

  /** The programs at and below the selected folder, and the folder rules that concern it. */
  readonly folderDetail = computed(() => {
    const k = this.folderKey();
    const s = this.state();
    if (!k || !s) return null;
    const under = (p: string) => p.toLowerCase().startsWith(k + '\\');
    const programs = this.folderShown().filter((i) => i.kind === 'program' && under(i.image));
    const rules = this.folderItems()
      .filter((i) => i.kind === 'rule' && (k + '\\').startsWith(i.folder! + '\\'))
      .map((i) => ({ i: i.rule!, r: s.rules[i.rule!], scope: i.folder === k ? 'this folder' : 'a parent folder' }));
    const below = this.folderItems()
      .filter((i) => i.kind === 'rule' && i.folder!.startsWith(k + '\\'))
      .map((i) => ({ i: i.rule!, r: s.rules[i.rule!], scope: 'a subfolder' }));
    return { path: this.folderPath(k), programs, rules: [...rules, ...below] };
  });

  /** The selected folder as written in the recording (the key is lower case). */
  private folderPath(k: string): string {
    const hit = this.folderItems().find((i) => i.image.toLowerCase().startsWith(k + '\\'));
    return hit ? hit.image.slice(0, k.length) : k;
  }

  folderSelect(e: { node: TreeNode }): void {
    this.folderKey.set((e.node.key as string) ?? null);
  }

  folderToggle(e: { node: TreeNode }, open: boolean): void {
    const k = e.node.key as string;
    this.folderExpanded.update((cur) => {
      const next = { ...cur };
      if (open) next[k] = true;
      else delete next[k];
      return next;
    });
  }

  ruleNumbers(l: number[]): string {
    return l.map((i) => i + 1).join(', ');
  }

  relative(image: string): string {
    const k = this.folderKey();
    return k ? image.slice(k.length + 1) : image;
  }

  resultSeverity(r: string): 'success' | 'danger' | 'warn' {
    return r === 'allowed' ? 'success' : r === 'denied' ? 'danger' : 'warn';
  }

  decided(o: Outcome): string {
    if (o.by >= 0) return 'rule ' + (o.by + 1);
    if (o.byBuiltIn) return 'client: ' + o.byBuiltIn;
    return o.result === 'blocked' ? 'no rule applies' : '';
  }

  showRule(i: number): void {
    this.tab = 'rules';
    setTimeout(() => document.getElementById('rule-' + i)?.scrollIntoView({ block: 'center' }));
  }

  run(what: 'reset' | 'save' | 'load' | 'export' | 'reload'): void {
    const s = this.state();
    // A Refresh that found nothing new keeps the earlier baseline, so a Refresh pressed before the share was updated
    // does not hide what arrives with the next one.
    if (what === 'reload' && s && (!this.before() || this.newsText() !== 'nothing new')) {
      this.before.set({
        at: new Date().toTimeString().slice(0, 5),
        starts: new Map(s.evaluation.programs.map((o) => [o.image.toLowerCase(), o.starts])),
        blocks: new Map((s.recording.blockedByAR ?? []).map((x) => [x.image.toLowerCase(), x.events])),
      });
    }
    this.busy.set(true);
    // reload keeps the rules in the list (focus, edits): only the recording and the evaluation are new
    this.api.post(what).subscribe({ next: (s) => this.take(s, what === 'reload', what === 'reload'), error: (e) => this.fail(e) });
  }

  day(t?: string): string {
    return t ? t.slice(0, 10) + ' ' + t.slice(11, 16) : '';
  }
}

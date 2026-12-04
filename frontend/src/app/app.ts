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
import { Api, Choice, ChoiceOption, Outcome, Rule, State } from './core/api';
import { ThemeService } from './core/theme.service';

type Filter = 'all' | 'allowed' | 'denied' | 'blocked' | 'writable' | 'client' | 'new';

/** What the viewer showed just before Refresh: starts per program and block events per program (lower case path). */
interface Before {
  at: string;
  starts: Map<string, number>;
  blocks: Map<string, number>;
}

@Component({
  selector: 'arw-root',
  imports: [
    FormsModule, ButtonModule, InputTextModule, MessageModule, SelectModule, SelectButtonModule, TableModule,
    TabsModule, TagModule, ToastModule, ToggleSwitchModule, TooltipModule,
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
  private take(s: State, keepLocal = false): void {
    this.state.set(s);
    const local = this.rules();
    if (keepLocal && local.length === s.rules.length) {
      local.forEach((r, i) => (r.id ||= s.rules[i].id));
    } else {
      this.rules.set(s.rules.map((r) => ({ ...r })));
    }
    this.error.set('');
    this.busy.set(false);
    if (s.message) {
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
    this.api.post(what).subscribe({ next: (s) => this.take(s, what === 'reload'), error: (e) => this.fail(e) });
  }

  day(t?: string): string {
    return t ? t.slice(0, 10) + ' ' + t.slice(11, 16) : '';
  }
}

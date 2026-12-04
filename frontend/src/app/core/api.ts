import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';

/** Shapes of internal/view (Go). */
export interface Rule {
  id: string;
  on: boolean;
  action: number; // 0 Allow, 1 Deny
  match: number; // 0 Contains, 1 Equals, 2 Hash, 3 Starts With, 4 Ends With, 5 Signed
  value: string;
  reason: string;
  origin: string;
  step?: string;
  knowledge?: string[];
  internal: boolean;
  group?: string; // the choice group this rule belongs to
  choice?: string; // signed | folders | hashes
}

/** One way to allow the programs of a group (Go recommend.Option). */
export interface ChoiceOption {
  kind: 'signed' | 'folders' | 'hashes';
  label: string;
  rules: { action: number; match: number; value: string; reason: string; step: string; knowledge?: string[]; internal: boolean }[];
  note: string;
  unavailable?: string;
}

/** A group of programs (one signer, or one folder) with the ways to allow them (Go recommend.Choice). */
export interface Choice {
  group: string;
  programs: string[];
  starts: number;
  proposed: string;
  options: ChoiceOption[];
}

export interface Covers {
  starts: number;
  programs: string[];
  users: string[];
  hosts: string[];
  firstSeen?: string;
  lastSeen?: string;
}

export interface RuleStat {
  decides: Covers;
  matches: number;
  warnings: string[];
}

export interface Suggestion {
  action: number;
  match: number;
  value: string;
  reason: string;
}

export interface Outcome {
  image: string;
  class: string;
  userWritable: boolean;
  signer?: string;
  signerKind?: string;
  trusted: boolean;
  sha256?: string;
  unreadable: boolean;
  starts: number;
  users: string[];
  hosts: string[];
  firstSeen: string;
  lastSeen: string;
  result: 'allowed' | 'denied' | 'blocked';
  by: number;
  byBuiltIn?: string;
  byInternal: boolean;
  matching: number[];
  suggest: Suggestion[];
}

export interface Evaluation {
  mode: 'denyAllExcept' | 'allowAllExcept' | 'none';
  programs: Outcome[];
  rules: RuleStat[];
  counts: { allowed: number; denied: number; blocked: number; allowedStarts: number; deniedStarts: number; blockedStarts: number };
}

/** A program Application Restrictions blocked during the recording (events 5002/5003). */
export interface Blocked {
  image: string;
  events: number;
  ids: number[];
  hosts: string[];
  first: string;
  last: string;
  linked: boolean;
  hash?: string;
}

export interface Input {
  file: string;
  host: string;
  collector: string;
  from?: string;
  to?: string;
  starts: number;
}

export interface State {
  tool: string;
  version: string;
  name: string;
  out: string;
  recording: {
    inputs: Input[];
    period: [string, string];
    since?: string;
    startsCounted: number;
    startsSkipped: { systemOrService: number; arWatcher: number; excluded: number; duplicate: number; beforeSince: number };
    arEvents: { time: string; host: string; id: number; data: string[] }[];
    blockedByAR: Blocked[];
  };
  knowledge: { version: string; files: string[]; counts: string; unreviewed: number };
  rules: Rule[];
  evaluation: Evaluation;
  kept: string[];
  choices: Choice[];
  notes: { text: string; label?: string; knowledge?: string; internal?: boolean }[];
  matchNames: Record<string, string>;
  saved?: string;
  files?: string[];
  message?: string;
}

@Injectable({ providedIn: 'root' })
export class Api {
  private http = inject(HttpClient);

  state(): Observable<State> {
    return this.http.get<State>('/api/state');
  }
  putRules(rules: Rule[]): Observable<State> {
    return this.http.put<State>('/api/rules', { rules });
  }
  putKept(kept: string[]): Observable<State> {
    return this.http.put<State>('/api/kept', { kept });
  }
  post(what: 'reset' | 'save' | 'load' | 'export' | 'reload'): Observable<State> {
    return this.http.post<State>('/api/' + what, {});
  }
}

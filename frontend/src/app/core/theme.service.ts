import { Injectable, signal } from '@angular/core';

const KEY = 'arwatcher.theme';

/** Light/dark switch. index.html applies the stored choice before the first paint; this keeps it in step. */
@Injectable({ providedIn: 'root' })
export class ThemeService {
  readonly dark = signal(document.documentElement.getAttribute('data-theme') === 'dark');

  toggle(): void {
    const dark = !this.dark();
    this.dark.set(dark);
    if (dark) document.documentElement.setAttribute('data-theme', 'dark');
    else document.documentElement.removeAttribute('data-theme');
    try {
      localStorage.setItem(KEY, dark ? 'dark' : 'light');
    } catch {
      /* storage blocked: the choice lasts for this page only */
    }
  }
}

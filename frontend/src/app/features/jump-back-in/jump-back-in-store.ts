import { DestroyRef, inject, Injectable, signal } from '@angular/core';
import { wasAway } from './jump-back-in';

const ENABLED_STORAGE_KEY = 'overdrive.jumpBackIn';
const LAST_ACTIVITY_STORAGE_KEY = 'overdrive.jumpBackIn.lastActivity';

/** How often, at most, the time of the last activity is written down. */
const ACTIVITY_SAVE_INTERVAL_MILLISECONDS = 60_000;

/** What the user does that counts as using Overdrive. */
const ACTIVITY_EVENTS = ['pointerdown', 'keydown', 'wheel'] as const;

/**
 * Jump back in: after six hours without using Overdrive, open or not, offers
 * the latest tasks to resume. The choice and the time of the last activity
 * are kept on this computer.
 */
@Injectable({ providedIn: 'root' })
export class JumpBackInStore {
  readonly enabled = signal(readEnabled());
  /** Whether the panel of the tasks to resume shows. */
  readonly open = signal(false);

  private lastActivity = readLastActivity();
  private lastSave = 0;

  constructor() {
    this.noteActivity();
    const listener = (): void => this.noteActivity();
    for (const type of ACTIVITY_EVENTS) {
      document.addEventListener(type, listener, { capture: true, passive: true });
    }
    inject(DestroyRef).onDestroy(() => {
      for (const type of ACTIVITY_EVENTS) {
        document.removeEventListener(type, listener, { capture: true });
      }
    });
  }

  setEnabled(enabled: boolean): void {
    this.enabled.set(enabled);
    if (!enabled) {
      this.open.set(false);
    }
    try {
      localStorage.setItem(ENABLED_STORAGE_KEY, String(enabled));
    } catch {
      // Without storage, the choice lasts until the window closes.
    }
  }

  close(): void {
    this.open.set(false);
  }

  /** Opens the panel when the user comes back after a long while. */
  private noteActivity(now = Date.now()): void {
    if (this.enabled() && wasAway(this.lastActivity, now)) {
      this.open.set(true);
    }
    this.lastActivity = now;
    if (now - this.lastSave >= ACTIVITY_SAVE_INTERVAL_MILLISECONDS) {
      this.lastSave = now;
      try {
        localStorage.setItem(LAST_ACTIVITY_STORAGE_KEY, String(now));
      } catch {
        // Without storage, only the time away with the window open counts.
      }
    }
  }
}

function readEnabled(): boolean {
  try {
    return localStorage.getItem(ENABLED_STORAGE_KEY) === 'true';
  } catch {
    return false;
  }
}

function readLastActivity(): number | undefined {
  try {
    const value = Number(localStorage.getItem(LAST_ACTIVITY_STORAGE_KEY));
    return value > 0 ? value : undefined;
  } catch {
    return undefined;
  }
}

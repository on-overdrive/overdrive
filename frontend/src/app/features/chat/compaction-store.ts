import { Injectable, signal } from '@angular/core';

/** How long a compaction shows at most, should its end never be seen. */
const COMPACTION_LIFETIME_MILLISECONDS = 5 * 60_000;

/** Tells whether a text sent to an agent asks it to compact its conversation. */
export function isCompactCommand(text: string): boolean {
  return /^\/compact(\s|$)/.test(text.trim());
}

/**
 * The agents asked to compact their conversation, by terminal, until their
 * transcript tells the compaction ended. The chat and the context meter
 * both start one.
 */
@Injectable({ providedIn: 'root' })
export class CompactionStore {
  private readonly compacting = signal<ReadonlySet<string>>(new Set());
  private readonly timers = new Map<string, ReturnType<typeof setTimeout>>();

  isCompacting(terminalId: string): boolean {
    return this.compacting().has(terminalId);
  }

  start(terminalId: string): void {
    clearTimeout(this.timers.get(terminalId));
    this.timers.set(
      terminalId,
      setTimeout(() => this.finish(terminalId), COMPACTION_LIFETIME_MILLISECONDS),
    );
    this.compacting.update((current) => new Set(current).add(terminalId));
  }

  finish(terminalId: string): void {
    clearTimeout(this.timers.get(terminalId));
    this.timers.delete(terminalId);
    if (!this.compacting().has(terminalId)) {
      return;
    }
    this.compacting.update((current) => {
      const next = new Set(current);
      next.delete(terminalId);
      return next;
    });
  }
}

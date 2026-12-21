import { signal } from '@angular/core';

/** How long the chat shows the agent at work after a message, before its status says so. */
const EXPECTED_WORK_MILLISECONDS = 10_000;

/**
 * Whether a message was just sent: the agent is shown at work before its
 * status tells, for a while at most.
 */
export class ExpectedWork {
  readonly expected = signal(false);
  private timer: ReturnType<typeof setTimeout> | undefined;

  start(): void {
    clearTimeout(this.timer);
    this.expected.set(true);
    this.timer = setTimeout(() => this.expected.set(false), EXPECTED_WORK_MILLISECONDS);
  }

  stop(): void {
    clearTimeout(this.timer);
    this.expected.set(false);
  }
}

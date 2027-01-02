import { afterEach, vi } from 'vitest';

/**
 * Common to every spec, which share one window: what a spec does to reach a
 * pretend backend must not leak into the next ones.
 */
type Host = { _wails?: unknown };

const fetchOfTheWindow = globalThis.fetch;

// Without a backend, a call to the Wails runtime that no spec answers waits
// forever rather than failing later, on a refused connection, in another spec.
globalThis.fetch = ((input: RequestInfo | URL, init?: RequestInit) => {
  const address = input instanceof Request ? input.url : String(input);
  if (address.includes('/wails/')) {
    return new Promise<Response>(() => undefined);
  }
  return fetchOfTheWindow(input, init);
}) as typeof fetch;

/** Enough for the few frames jsdom may ask for one after the other. */
const FRAMES_MILLISECONDS = 100;

/**
 * Puts the timers back after a spec that used fake ones, which leaves that to
 * this function. The window draws its frames with one timer, started when the
 * focus or the styles change: lost with the fake clock, it would never let a
 * frame run again, nor `requestAnimationFrame`, in any later spec.
 */
function restoreTimers(): void {
  if (vi.isFakeTimers()) {
    vi.advanceTimersByTime(FRAMES_MILLISECONDS);
    vi.useRealTimers();
  }
}

afterEach(() => {
  restoreTimers();
  vi.unstubAllGlobals();
  delete (window as Host)._wails;
});

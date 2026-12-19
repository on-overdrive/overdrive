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

afterEach(() => {
  vi.unstubAllGlobals();
  delete (window as Host)._wails;
});

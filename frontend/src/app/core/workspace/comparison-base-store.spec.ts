import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ComparisonBaseStore } from './comparison-base-store';

describe('ComparisonBaseStore', () => {
  beforeEach(() => localStorage.clear());
  afterEach(() => {
    localStorage.clear();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it('gives the backend the choices it does not know, then each new one', async () => {
    localStorage.setItem(
      'overdrive.comparison-bases',
      JSON.stringify({ known: 'develop', old: 'release' }),
    );
    vi.stubGlobal('chrome', { webview: { postMessage: () => undefined } });
    const saved: unknown[][] = [];
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      const values: unknown[] = JSON.parse(String(options?.body)).args.args;
      if (values.length === 0) {
        return Response.json({ known: 'develop' });
      }
      saved.push(values);
      return Response.json(null);
    });
    const store = TestBed.inject(ComparisonBaseStore);
    await vi.waitFor(() => expect(saved).toEqual([['old', 'release']]));

    store.choose('new', 'main');
    store.choose('new', '');
    await vi.waitFor(() =>
      expect(saved.slice(1)).toEqual([
        ['new', 'main'],
        ['new', ''],
      ]),
    );
  });
});

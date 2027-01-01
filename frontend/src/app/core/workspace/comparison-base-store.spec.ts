import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ToastStore } from '@core/notifications/toast-store';
import { ComparisonBaseStore } from './comparison-base-store';

describe('ComparisonBaseStore', () => {
  /** What the backend keeps. */
  let kept: Record<string, string>;
  let refuses: boolean;
  /** The branch the backend takes longer to save. */
  let slowBranch: string;
  const showFailure = vi.fn();

  beforeEach(() => {
    localStorage.clear();
    kept = { known: 'develop' };
    refuses = false;
    slowBranch = '';
    showFailure.mockReset();
    vi.stubGlobal('chrome', { webview: { postMessage: () => undefined } });
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      const [taskId, branch] = JSON.parse(String(options?.body)).args.args as string[];
      if (taskId === undefined) {
        return Response.json(kept);
      }
      if (refuses) {
        return new Response('the database is busy', { status: 422 });
      }
      if (branch === slowBranch) {
        await new Promise((resolve) => setTimeout(resolve, 20));
      }
      kept[taskId] = branch;
      return Response.json(null);
    });
    TestBed.configureTestingModule({
      providers: [{ provide: ToastStore, useValue: { showFailure } }],
    });
  });
  afterEach(() => {
    localStorage.clear();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it('hands the choices of the window over to the backend, once', async () => {
    localStorage.setItem('overdrive.comparison-bases', JSON.stringify({ old: 'release' }));
    const store = TestBed.inject(ComparisonBaseStore);
    await store.loaded;
    expect(kept).toEqual({ known: 'develop', old: 'release' });
    expect([store.chosenFor('known'), store.chosenFor('old')]).toEqual(['develop', 'release']);
    expect(localStorage.getItem('overdrive.comparison-bases')).toBeNull();
  });

  it('prefers what the user chooses while the former choices are read', async () => {
    localStorage.setItem('overdrive.comparison-bases', JSON.stringify({ old: 'release' }));
    const store = TestBed.inject(ComparisonBaseStore);
    const changes = [store.choose('old', 'develop'), store.choose('known', '')];
    await Promise.all([store.loaded, ...changes]);
    expect([store.chosenFor('old'), store.chosenFor('known')]).toEqual(['develop', '']);
    expect(kept).toEqual({ old: 'develop', known: '' });
  });

  it('saves the choices of a task in their order, however long each takes', async () => {
    const store = TestBed.inject(ComparisonBaseStore);
    slowBranch = 'develop';
    await Promise.all([store.choose('new', 'develop'), store.choose('new', 'release')]);
    expect(store.chosenFor('new')).toBe('release');
    expect(kept['new']).toBe('release');
  });

  it('shows the branch the backend keeps, even when a change fails', async () => {
    const store = TestBed.inject(ComparisonBaseStore);
    await store.loaded;
    await store.choose('known', 'main');
    expect(kept['known']).toBe('main');

    refuses = true;
    await store.choose('known', '');
    expect(store.chosenFor('known')).toBe('main');
    expect(showFailure).toHaveBeenCalledOnce();
  });
});

import { TestBed } from '@angular/core/testing';
import { setTransport } from '@wailsio/runtime';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Status } from '@backend/features/updates';
import { ToastStore } from '@core/notifications/toast-store';
import { UpdateStore } from './update-store';

function olderRelease(version: string): Status {
  return {
    currentVersion: '0.9.0',
    state: 'available',
    installBlocker: '',
    release: { version, name: '', publishedAt: '', url: '', size: 0, changes: [], older: true },
  };
}

describe('UpdateStore chosen version', () => {
  /** Answers the check of a chosen version: the only call with an argument. */
  const checkVersion = vi.fn<(version: string) => Promise<Status>>();
  let store: UpdateStore;

  beforeEach(() => {
    checkVersion.mockReset();
    setTransport({
      call: (_object: number, _method: number, _window: string, options: { args: string[] }) =>
        checkVersion(options.args[0]),
    });
    TestBed.configureTestingModule({
      providers: [{ provide: ToastStore, useValue: { showFailure: vi.fn(), show: vi.fn() } }],
    });
    store = TestBed.inject(UpdateStore);
  });

  afterEach(() => setTransport(null));

  it('opens the dialog on the chosen version, for the user to confirm', async () => {
    checkVersion.mockResolvedValue(olderRelease('0.8.0'));
    await store.chooseVersion('0.8.0');
    expect(checkVersion).toHaveBeenCalledWith('0.8.0');
    expect(store.dialogOpen()).toBe(true);
    expect(store.phase()).toBe('available');
    expect(store.release()?.older).toBe(true);
  });

  it('says why a version cannot be offered', async () => {
    checkVersion.mockRejectedValue(new Error('this version is not published'));
    await store.chooseVersion('0.1.0');
    expect(store.phase()).toBe('check-failed');
    expect(store.error()).toContain('not published');
  });

  it('leaves an installation under way alone', async () => {
    store.phase.set('downloading');
    await store.chooseVersion('0.8.0');
    expect(checkVersion).not.toHaveBeenCalled();
    expect(store.phase()).toBe('downloading');
  });
});

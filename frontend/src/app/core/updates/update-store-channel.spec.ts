import { TestBed } from '@angular/core/testing';
import { setTransport } from '@wailsio/runtime';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Channel, type Status } from '@backend/features/updates';
import { ToastStore } from '@core/notifications/toast-store';
import { UpdateStore } from './update-store';

function status(version: string | null): Status {
  return {
    currentVersion: '0.8.0',
    state: version ? 'available' : 'up-to-date',
    installBlocker: '',
    release: version
      ? { version, name: '', publishedAt: '', url: '', size: 0, changes: [], older: false }
      : null,
  };
}

describe('UpdateStore channel', () => {
  const showFailure = vi.fn();
  /** Saves the channel: the only call of the store with an argument. */
  const save = vi.fn<(channel: Channel) => Promise<void>>();
  const check = vi.fn<() => Promise<Status>>();
  let store: UpdateStore;

  beforeEach(() => {
    showFailure.mockReset();
    save.mockReset().mockResolvedValue(undefined);
    check.mockReset();
    setTransport({
      call: (_object: number, _method: number, _window: string, options: { args: Channel[] }) =>
        options.args.length > 0 ? save(options.args[0]) : check(),
    });
    TestBed.configureTestingModule({
      providers: [{ provide: ToastStore, useValue: { showFailure, show: vi.fn() } }],
    });
    store = TestBed.inject(UpdateStore);
  });

  afterEach(() => setTransport(null));

  it('offers the update of the chosen channel without opening the dialog', async () => {
    check.mockResolvedValue(status('0.9.0-dev'));
    await store.setChannel(Channel.ChannelDevelopment);
    expect(save).toHaveBeenCalledWith(Channel.ChannelDevelopment);
    expect(store.phase()).toBe('available');
    expect(store.release()?.version).toBe('0.9.0-dev');
    expect(store.dialogOpen()).toBe(false);
  });

  it('drops the development version on offer when going back to stable', async () => {
    check.mockResolvedValueOnce(status('0.9.0-dev')).mockResolvedValueOnce(status(null));
    await store.setChannel(Channel.ChannelDevelopment);
    await store.setChannel(Channel.ChannelStable);
    expect(check).toHaveBeenCalledTimes(2);
    expect(store.release()).toBeNull();
    expect(store.phase()).toBe('idle');
  });

  it('ignores the late answer of a channel left meanwhile', async () => {
    let answerDevelopment: (status: Status) => void = () => undefined;
    const development = new Promise<Status>((resolve) => (answerDevelopment = resolve));
    check.mockReturnValueOnce(development).mockResolvedValueOnce(status(null));
    const first = store.setChannel(Channel.ChannelDevelopment);
    await vi.waitFor(() => expect(check).toHaveBeenCalledTimes(1));
    await store.setChannel(Channel.ChannelStable);
    answerDevelopment(status('0.9.0-dev'));
    await first;
    expect(store.release()).toBeNull();
    expect(store.phase()).toBe('idle');
  });

  it('keeps the previous channel when it cannot be saved', async () => {
    save.mockRejectedValue(new Error('the database is closed'));
    await store.setChannel(Channel.ChannelDevelopment);
    expect(store.channel()).toBe(Channel.ChannelStable);
    expect(showFailure).toHaveBeenCalled();
    expect(check).not.toHaveBeenCalled();
  });

  it('leaves an installation under way alone', async () => {
    store.phase.set('ready');
    await store.setChannel(Channel.ChannelDevelopment);
    expect(save).toHaveBeenCalled();
    expect(store.phase()).toBe('ready');
    expect(check).not.toHaveBeenCalled();
  });
});

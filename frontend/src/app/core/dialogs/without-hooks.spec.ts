import { TestBed } from '@angular/core/testing';
import { ConfirmationStore } from './confirmation-store';
import { describe, expect, it, vi } from 'vitest';
import { WithoutHooks } from './without-hooks';

const failure = (kind: string) =>
  new Error(JSON.stringify({ kind, message: 'the pre-commit hook failed', details: 'line 3' }));

describe('WithoutHooks', () => {
  const setup = () => ({
    offers: TestBed.inject(WithoutHooks),
    confirmations: TestBed.inject(ConfirmationStore),
    withoutHooks: vi.fn(async () => 'without'),
  });

  it('asks nothing when the action succeeds', async () => {
    const { offers, confirmations, withoutHooks } = setup();
    await expect(offers.offer('commit', async () => 'with', withoutHooks)).resolves.toBe('with');
    expect(confirmations.pending()).toBeUndefined();
    expect(withoutHooks).not.toHaveBeenCalled();
  });

  it('offers the way out of a hook that failed', async () => {
    const { offers, confirmations, withoutHooks } = setup();
    const result = offers.offer(
      'commit',
      () => Promise.reject(failure('hookFailed')),
      withoutHooks,
    );
    await vi.waitFor(() => expect(confirmations.pending()).toBeDefined());
    expect(confirmations.pending()).toMatchObject({
      details: 'the pre-commit hook failed\n\nline 3',
      confirmLabel: 'Commit without hooks',
    });
    expect(withoutHooks).not.toHaveBeenCalled();
    confirmations.answer(true);
    await expect(result).resolves.toBe('without');
  });

  it('leaves the failure when the user gives up', async () => {
    const { offers, confirmations, withoutHooks } = setup();
    const error = failure('hookFailed');
    const result = offers.offer('push', () => Promise.reject(error), withoutHooks);
    const outcome = expect(result).rejects.toBe(error);
    await vi.waitFor(() =>
      expect(confirmations.pending()?.confirmLabel).toBe('Push without hooks'),
    );
    confirmations.answer(false);
    await outcome;
    expect(withoutHooks).not.toHaveBeenCalled();
  });

  it.each([
    ['merge', 'Merge without hooks'],
    ['rebase', 'Rebase without hooks'],
    ['pull', 'Pull without hooks'],
    ['rename', 'Rename without hooks'],
    ['delete', 'Delete without hooks'],
    ['restore', 'Restore without hooks'],
  ] as const)('names the %s it goes on with', async (action, label) => {
    const { offers, confirmations, withoutHooks } = setup();
    const result = offers.offer(action, () => Promise.reject(failure('hookFailed')), withoutHooks);
    await vi.waitFor(() => expect(confirmations.pending()?.confirmLabel).toBe(label));
    confirmations.answer(true);
    await expect(result).resolves.toBe('without');
  });

  // Without the hooks, git would need that sandbox all the same.
  it.each(['gitFailed', 'sandboxUnavailable'])('offers nothing for %s', async (kind) => {
    const { offers, confirmations, withoutHooks } = setup();
    const error = failure(kind);
    await expect(offers.offer('push', () => Promise.reject(error), withoutHooks)).rejects.toBe(
      error,
    );
    expect(confirmations.pending()).toBeUndefined();
  });
});

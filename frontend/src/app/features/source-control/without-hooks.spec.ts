import { TestBed } from '@angular/core/testing';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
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

  it.each(['hookFailed', 'sandboxUnavailable'])('offers the way out of %s', async (kind) => {
    const { offers, confirmations, withoutHooks } = setup();
    const result = offers.offer('commit', () => Promise.reject(failure(kind)), withoutHooks);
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

  it('offers nothing for another failure', async () => {
    const { offers, confirmations, withoutHooks } = setup();
    const error = failure('gitFailed');
    await expect(offers.offer('push', () => Promise.reject(error), withoutHooks)).rejects.toBe(
      error,
    );
    expect(confirmations.pending()).toBeUndefined();
  });
});

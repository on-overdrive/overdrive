import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ProjectChecksStore } from './project-checks-store';

describe('ProjectChecksStore', () => {
  /** Answers a call of the backend from its arguments. */
  const backend = vi.fn<(...values: unknown[]) => unknown>();

  beforeEach(() => {
    backend.mockReset();
    vi.stubGlobal('_wails', undefined);
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) =>
      Response.json(backend(...JSON.parse(String(options?.body)).args.args) ?? null),
    );
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it('tells a project without a command from one that is not read yet', async () => {
    const store = TestBed.inject(ProjectChecksStore);
    expect(store.commandOf('web')).toBeUndefined();
    backend.mockReturnValue('');
    await store.load('web');
    expect(store.commandOf('web')).toBe('');
    expect(store.commandOf('api')).toBeUndefined();
  });

  it('shows everywhere what was saved, as the backend keeps it', async () => {
    const store = TestBed.inject(ProjectChecksStore);
    await store.save('web', '  npm test ');
    expect(backend).toHaveBeenCalledExactlyOnceWith('web', 'npm test');
    expect(store.commandOf('web')).toBe('npm test');
  });

  it('keeps the previous command when the new one could not be saved', async () => {
    const store = TestBed.inject(ProjectChecksStore);
    await store.save('web', 'npm test');
    backend.mockImplementation(() => {
      throw new Error('disk full');
    });
    await expect(store.save('web', 'make')).rejects.toThrow();
    expect(store.commandOf('web')).toBe('npm test');
  });
});

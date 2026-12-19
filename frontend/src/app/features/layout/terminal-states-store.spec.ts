import { ApplicationRef, Injector, effect, runInInjectionContext } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { setTransport } from '@wailsio/runtime';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { TerminalStatesStore } from './terminal-states-store';

/** The identifier the generated bindings give terminals.Service.Describe. */
const DESCRIBE_METHOD_ID = 2889310878;

describe('TerminalStatesStore', () => {
  let describeCalls = 0;

  beforeEach(() => {
    TestBed.resetTestingModule();
    describeCalls = 0;
    (window as unknown as { _wails?: unknown })._wails = {};
    setTransport({
      call: async (_object: number, _method: number, _window: string, args: unknown) => {
        if ((args as { methodID?: number }).methodID === DESCRIBE_METHOD_ID) {
          describeCalls++;
        }
        return { exists: true, running: true, exitCode: 0, detectedProvider: '' };
      },
    });
  });

  afterEach(() => {
    setTransport(null);
    delete (window as unknown as { _wails?: unknown })._wails;
  });

  it('describes a terminal once when an effect refreshes it', async () => {
    const store = TestBed.inject(TerminalStatesStore);
    runInInjectionContext(TestBed.inject(Injector), () =>
      effect(() => void store.refresh('task:agent')),
    );

    for (let round = 0; round < 5; round++) {
      TestBed.inject(ApplicationRef).tick();
      await new Promise((resolve) => setTimeout(resolve));
    }

    expect(store.stateOf('task:agent').running).toBe(true);
    expect(describeCalls).toBe(1);
  });

  it('shows an agent as starting until its start ends, even when it fails', async () => {
    const store = TestBed.inject(TerminalStatesStore);
    let finish!: () => void;
    const started = store.whileStarting(
      'task:agent',
      () => new Promise<void>((resolve) => (finish = resolve)),
    );
    expect(store.starting('task:agent')).toBe(true);
    finish();
    await started;
    expect(store.starting('task:agent')).toBe(false);
    expect(store.stateOf('task:agent').running).toBe(true);

    await expect(
      store.whileStarting('task:agent', () => Promise.reject(new Error('refused'))),
    ).rejects.toThrow('refused');
    expect(store.starting('task:agent')).toBe(false);
  });
});

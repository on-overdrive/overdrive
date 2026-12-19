import { TestBed } from '@angular/core/testing';
import type { Available } from '@backend/features/agents';
import { beforeEach, describe, expect, it } from 'vitest';
import { AgentsStore } from './agents-store';

function agent(identifier: string, installed: boolean, disabled = false): Available {
  return {
    identifier,
    displayName: identifier,
    executable: identifier,
    supportsResume: true,
    supportsHooks: true,
    supportsPrompt: true,
    source: 'built-in',
    installed,
    executablePath: '',
    disabled,
  } as Available;
}

describe('AgentsStore', () => {
  beforeEach(() => {
    TestBed.resetTestingModule();
    localStorage.clear();
  });

  it('offers only the agents installed and not turned off', () => {
    const store = TestBed.inject(AgentsStore);
    store.providers.set([
      agent('claude-code', true),
      agent('opencode', true, true),
      agent('codex', false),
    ]);
    expect(store.usable().map((provider) => provider.identifier)).toEqual(['claude-code']);
  });

  it('starts new work with another agent when the default one is turned off', () => {
    const store = TestBed.inject(AgentsStore);
    store.providers.set([agent('opencode', true, true), agent('claude-code', true)]);
    store.chosenDefault.set('opencode');
    store.rememberDefault('opencode');
    expect(store.defaultProvider()).toBe('claude-code');
  });
});

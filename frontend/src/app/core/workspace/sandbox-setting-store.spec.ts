import { TestBed } from '@angular/core/testing';
import { SandboxSettingStore } from './sandbox-setting-store';

describe('SandboxSettingStore', () => {
  it('is off until the setting of the agent is on', () => {
    const store = TestBed.inject(SandboxSettingStore);
    expect(store.isEnabled('claude-code')).toBe(false);

    store.record('claude-code', true);
    expect(store.isEnabled('claude-code')).toBe(true);
    expect(store.isEnabled('codex')).toBe(false);

    store.record('claude-code', false);
    expect(store.isEnabled('claude-code')).toBe(false);
  });
});

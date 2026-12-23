import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { AgentChoice, Stage } from '@backend/features/workflows';
import { AgentsStore } from '@core/workspace/agents-store';
import { SelectMenu } from '@shared/select-menu/select-menu';
import { By } from '@angular/platform-browser';
import { AGENT_OF_THE_TASK } from '../workflow-templates';
import { StageAgent } from './stage-agent';

describe('StageAgent', () => {
  const changed = vi.fn();
  const catalog = {
    modelFlag: '--model',
    models: ['opus'],
    efforts: ['low', 'high'],
    modes: [{ identifier: 'plan', label: 'Plan', description: 'Explores' }],
  };

  beforeEach(() => {
    vi.clearAllMocks();
    vi.stubGlobal('_wails', {});
    vi.spyOn(globalThis, 'fetch').mockImplementation(async () =>
      Response.json({ 'claude-code': catalog }),
    );
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  async function show(agent: AgentChoice) {
    const usable = signal([
      { identifier: 'claude-code', supportsPrompt: true },
      { identifier: 'silent', supportsPrompt: false },
    ]);
    TestBed.configureTestingModule({
      providers: [
        { provide: AgentsStore, useValue: { usable, displayName: (name: string) => name } },
      ],
    });
    const fixture = TestBed.createComponent(StageAgent);
    fixture.componentRef.setInput('stage', { id: 'build', agent } as Stage);
    fixture.componentInstance.changed.subscribe(changed);
    fixture.detectChanges();
    await vi.waitFor(() => expect(globalThis.fetch).toHaveBeenCalled());
    await fixture.whenStable();
    fixture.detectChanges();
    return {
      fixture,
      menus: () =>
        fixture.debugElement
          .queryAll(By.directive(SelectMenu))
          .map((menu) => menu.componentInstance as SelectMenu<string>),
    };
  }

  it('stays closed until asked for, then offers the agents that take an instruction', async () => {
    const { fixture, menus } = await show(AGENT_OF_THE_TASK);
    expect(menus()).toHaveLength(0);
    (fixture.nativeElement as HTMLElement).querySelector<HTMLElement>('.toggle')!.click();
    fixture.detectChanges();
    expect(menus()).toHaveLength(1);
    expect(
      menus()[0]
        .options()
        .map((option) => option.value),
    ).toEqual(['', 'claude-code']);
  });

  it('chooses the effort of an agent, and forgets it with another agent', async () => {
    const agent = { ...AGENT_OF_THE_TASK, providerIdentifier: 'claude-code', model: 'opus' };
    const { menus } = await show(agent);
    await vi.waitFor(() => expect(menus()).toHaveLength(3));
    menus()[1].value.set('high');
    expect(changed).toHaveBeenLastCalledWith({ ...agent, effort: 'high' });
    menus()[0].value.set('');
    expect(changed).toHaveBeenLastCalledWith(AGENT_OF_THE_TASK);
  });
});

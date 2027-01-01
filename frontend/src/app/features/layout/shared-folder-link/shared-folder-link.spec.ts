import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { LayoutNodeKind, TaskStatus, TerminalRole, type Task } from '@backend/domain';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { SharedFoldersStore } from '@core/workspace/shared-folders-store';
import { LayoutsStore } from '../layouts-store';
import { SharedFolderLink } from './shared-folder-link';

const FIRST = 'task:agent';
const SECOND = 'task:agent:second';

function agentTab(paneId: string, providerIdentifier: string) {
  const root = {
    kind: LayoutNodeKind.LayoutNodeKindPane,
    role: TerminalRole.TerminalRoleAgent,
    paneId,
    providerIdentifier,
  };
  return { id: paneId, title: '', root };
}

describe('SharedFolderLink', () => {
  const statuses = signal<Record<string, TaskStatus>>({});
  const reveal = vi.fn();

  beforeEach(() => {
    reveal.mockReset();
    statuses.set({
      [FIRST]: TaskStatus.TaskStatusRunning,
      [SECOND]: TaskStatus.TaskStatusRunning,
    });
    const layouts = signal({
      task: { activeTabId: FIRST, tabs: [agentTab(FIRST, ''), agentTab(SECOND, 'codex')] },
    });
    TestBed.configureTestingModule({
      providers: [
        {
          provide: AgentStatusesStore,
          useValue: { load: () => Promise.resolve(), ofTask: () => statuses() },
        },
        {
          provide: AgentsStore,
          useValue: { displayName: (name: string) => (name === 'codex' ? 'Codex' : 'Claude Code') },
        },
        { provide: LayoutsStore, useValue: { layouts, reveal } },
      ],
    });
  });

  async function shown(terminalId: string) {
    const fixture = TestBed.createComponent(SharedFolderLink);
    fixture.componentRef.setInput('task', { id: 'task', providerIdentifier: 'claude' } as Task);
    fixture.componentRef.setInput('terminalId', terminalId);
    await fixture.whenStable();
    const button = () => (fixture.nativeElement as HTMLElement).querySelector('button');
    return { fixture, button };
  }

  it('names the other agent at work in the folder, and goes to it', async () => {
    const { button } = await shown(FIRST);
    expect(button()?.textContent).toContain('Shares the folder with Codex');
    button()?.click();
    expect(reveal).toHaveBeenCalledWith('task', SECOND);
  });

  it('tells on both agents that they are in sync once one was told', async () => {
    vi.spyOn(TestBed.inject(SharedFoldersStore), 'inSync').mockReturnValue(true);
    const { button } = await shown(SECOND);
    expect(button()?.textContent).toContain('In sync with Claude Code');
  });

  it('goes once one of them is done', async () => {
    const { fixture, button } = await shown(FIRST);
    statuses.update((current) => ({ ...current, [SECOND]: TaskStatus.TaskStatusCompleted }));
    await fixture.whenStable();
    expect(button()).toBeNull();
  });
});

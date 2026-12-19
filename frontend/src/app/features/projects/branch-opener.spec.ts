import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { TerminalRole, type LayoutNode, type Task, type TerminalLayout } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { paneNode } from '@features/layout/layout-operations';
import { LayoutsStore } from '@features/layout/layouts-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { BranchOpener } from './branch-opener';

const MAIN = { id: 'main', worktreePath: '/project', providerIdentifier: '' } as Task;
const SHELL = paneNode('shell', TerminalRole.TerminalRoleShell);
const AGENT = {
  ...paneNode('main:agent', TerminalRole.TerminalRoleAgent),
  providerIdentifier: 'codex',
};
const MISSING = { exists: false, running: false, detectedProvider: '' };

describe('BranchOpener', () => {
  const startsOnBranch = signal(true);
  const installed = signal([{ identifier: 'claude-code' }]);
  const layouts = signal<Record<string, TerminalLayout>>({});
  const openAgentTab = vi.fn();
  const reveal = vi.fn();
  const startAgent = vi.fn();
  const showFailure = vi.fn();
  let states: Record<string, object>;
  let opener: BranchOpener;

  function show(...panes: LayoutNode[]): void {
    const tabs = panes.map((root) => ({ id: root.paneId ?? '', title: '', root }));
    layouts.set({ main: { taskId: 'main', tabs, activeTabId: '' } });
  }

  beforeEach(() => {
    vi.resetAllMocks();
    openAgentTab.mockResolvedValue('main:agent');
    startAgent.mockResolvedValue(undefined);
    startsOnBranch.set(true);
    installed.set([{ identifier: 'claude-code' }]);
    states = {};
    show(SHELL);
    TestBed.configureTestingModule({
      providers: [
        {
          provide: AgentsStore,
          useValue: {
            startsOnBranch,
            installed,
            usable: installed,
            defaultProvider: () => 'claude-code',
            displayName: () => 'Claude Code',
          },
        },
        {
          provide: LayoutsStore,
          useValue: { layouts, load: () => Promise.resolve(), openAgentTab, reveal },
        },
        { provide: TasksStore, useValue: { startAgent } },
        {
          provide: TerminalStatesStore,
          useValue: {
            refresh: (id: string) => Promise.resolve(states[id] ?? MISSING),
            whileStarting: (_id: string, start: () => Promise<void>) => start(),
          },
        },
        { provide: ToastStore, useValue: { showFailure } },
      ],
    });
    opener = TestBed.inject(BranchOpener);
  });

  it('only shows the workspace while the setting is off', async () => {
    startsOnBranch.set(false);
    await opener.open(MAIN);
    expect(TestBed.inject(SelectionStore).taskId()).toBe('main');
    expect(startAgent).not.toHaveBeenCalled();
  });

  it('starts the default agent in a workspace holding only a terminal', async () => {
    await opener.open(MAIN);
    expect(openAgentTab).toHaveBeenCalledWith('main', 'Claude Code', 'claude-code');
    expect(startAgent).toHaveBeenCalledWith('main', 'main:agent', 'claude-code', false);
  });

  it('starts one agent on a double click', async () => {
    await Promise.all([opener.open(MAIN), opener.open(MAIN)]);
    expect(openAgentTab).toHaveBeenCalledTimes(1);
  });

  it('leaves the tabs alone while an agent runs', async () => {
    show(SHELL, AGENT);
    states = { 'main:agent': { exists: true, running: true, detectedProvider: '' } };
    await opener.open(MAIN);
    show(SHELL);
    states = { shell: { exists: true, running: true, detectedProvider: 'claude-code' } };
    await opener.open(MAIN);
    expect(reveal).not.toHaveBeenCalled();
    expect(startAgent).not.toHaveBeenCalled();
  });

  it('resumes the agent of a tab not started since the launch', async () => {
    show(SHELL, AGENT);
    await opener.open(MAIN);
    expect(reveal).toHaveBeenCalledWith('main', 'main:agent');
    expect(openAgentTab).not.toHaveBeenCalled();
    expect(startAgent).toHaveBeenCalledWith('main', 'main:agent', 'codex', true);
  });

  it('shows an agent that stopped without starting it again', async () => {
    show(SHELL, AGENT);
    states = { 'main:agent': { exists: true, running: false, detectedProvider: '' } };
    await opener.open(MAIN);
    expect(reveal).toHaveBeenCalledWith('main', 'main:agent');
    expect(startAgent).not.toHaveBeenCalled();
  });

  it('opens the workspace as it is without any agent installed', async () => {
    installed.set([]);
    await opener.open(MAIN);
    expect(openAgentTab).not.toHaveBeenCalled();
    expect(showFailure).not.toHaveBeenCalled();
  });

  it('tells when the agent does not start', async () => {
    startAgent.mockRejectedValue(new Error('missing'));
    await opener.open(MAIN);
    expect(showFailure).toHaveBeenCalled();
  });
});

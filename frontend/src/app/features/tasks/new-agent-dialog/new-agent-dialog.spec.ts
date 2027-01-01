import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AgentsStore } from '@core/workspace/agents-store';
import { ClaudeAccountsStore } from '@core/workspace/claude-accounts-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { AgentStarter } from '../agent-starter';
import { NewAgentDialog } from './new-agent-dialog';

const TASK = {
  id: 'task',
  projectId: 'web',
  title: 'Login',
  worktreePath: '/web',
  providerIdentifier: 'claude-code',
};
const PROVIDERS = [
  { identifier: 'claude-code', displayName: 'Claude Code', installed: true, executable: 'claude' },
  { identifier: 'codex', displayName: 'Codex', installed: true, executable: 'codex' },
];

describe('NewAgentDialog', () => {
  const start = vi.fn(() => Promise.resolve());
  const accounts = signal([
    { identifier: 'home', name: 'Personal', default: true },
    { identifier: 'work', name: 'Work', default: false },
  ]);

  beforeEach(() => {
    vi.stubGlobal('_wails', undefined);
    start.mockClear();
    TestBed.configureTestingModule({
      providers: [
        { provide: TasksStore, useValue: { tasks: signal([TASK]) } },
        {
          provide: ProjectsStore,
          useValue: { projects: signal([{ id: 'web', claudeAccount: 'work' }]) },
        },
        {
          provide: AgentsStore,
          useValue: { usable: signal(PROVIDERS), defaultProvider: () => 'claude-code' },
        },
        {
          provide: ClaudeAccountsStore,
          useValue: {
            accounts,
            configured: () => accounts().length > 1,
            resolve: (identifier: string) => identifier || 'home',
          },
        },
        { provide: AgentStarter, useValue: { start } },
      ],
    });
    TestBed.inject(SelectionStore).openNewAgent('task');
  });

  function render(): HTMLElement {
    const fixture = TestBed.createComponent(NewAgentDialog);
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  async function startAgent(element: HTMLElement): Promise<void> {
    element.querySelector<HTMLButtonElement>('.button.primary')!.click();
    await new Promise((resolve) => setTimeout(resolve));
  }

  it('starts Claude Code with the account of the project when there are several', async () => {
    const element = render();
    expect(element.querySelector('app-select-menu')).not.toBeNull();
    await startAgent(element);
    expect(start).toHaveBeenCalledWith(TASK, 'claude-code', 'work');
  });

  it('offers no account for another agent', async () => {
    const element = render();
    element.querySelector<HTMLInputElement>('input[value="codex"]')!.click();
    TestBed.tick();
    expect(element.querySelector('app-select-menu')).toBeNull();
    await startAgent(element);
    expect(start).toHaveBeenCalledWith(TASK, 'codex', null);
  });
});

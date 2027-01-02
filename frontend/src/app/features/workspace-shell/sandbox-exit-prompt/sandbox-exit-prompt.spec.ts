import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it, vi } from 'vitest';
import { Action, Decision, type Exit } from '@backend/features/sandboxexits';
import { SandboxExitsStore } from '@core/workspace/sandbox-exits-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { SandboxExitPrompt } from './sandbox-exit-prompt';

const exit = (id: string, command: string) =>
  ({
    id,
    command,
    action: Action.ActionRun,
    grantable: true,
    taskId: 'task',
    taskTitle: 'Task',
    directory: '.',
    reason: 'tests',
  }) as Exit;

describe('SandboxExitPrompt', () => {
  it('asks for the first command no view shows, with the four answers', async () => {
    for (const provide of [TasksStore, WorkspaceActions]) {
      TestBed.overrideProvider(provide, { useValue: {} });
    }
    const store = TestBed.inject(SandboxExitsStore);
    const decide = vi.spyOn(store, 'decide').mockResolvedValue(undefined);
    store.exits.set([exit('first', 'docker ps'), exit('second', 'brew install jq')]);
    const shown = signal([exit('first', 'docker ps')]);
    TestBed.runInInjectionContext(() => store.showIn({}, shown));

    const fixture = TestBed.createComponent(SandboxExitPrompt);
    await fixture.whenStable();
    const host = fixture.nativeElement as HTMLElement;
    expect(host.querySelector('pre')!.textContent).toBe('brew install jq');
    const answers = [...host.querySelectorAll<HTMLButtonElement>('.actions button')];
    answers.forEach((answer) => answer.click());
    expect(decide.mock.calls).toEqual(
      [
        Decision.DecisionDeny,
        Decision.DecisionProject,
        Decision.DecisionSession,
        Decision.DecisionOnce,
      ].map((decision) => ['second', decision]),
    );

    shown.set([]);
    await fixture.whenStable();
    expect(host.querySelector('pre')!.textContent).toBe('docker ps');
  });

  it('asks each time for what a command that names no agent would keep', async () => {
    for (const provide of [TasksStore, WorkspaceActions]) {
      TestBed.overrideProvider(provide, { useValue: {} });
    }
    const store = TestBed.inject(SandboxExitsStore);
    store.exits.set([
      {
        ...exit('hook', 'make setup'),
        action: Action.ActionHook,
        subject: 'shop',
        grantable: false,
        taskId: '',
        taskTitle: '',
      },
    ]);
    const fixture = TestBed.createComponent(SandboxExitPrompt);
    await fixture.whenStable();
    const host = fixture.nativeElement as HTMLElement;
    expect(host.querySelector('.title')!.textContent).toContain(
      'Run this after each new worktree of shop?',
    );
    expect(host.querySelector('.task')).toBeNull();
    expect(host.querySelector('.origin')!.textContent).toContain('names no agent');
    const answers = [...host.querySelectorAll('.actions button')];
    expect(answers.map((answer) => answer.textContent!.trim())).toEqual(['Deny', 'Allow once']);

    store.exits.update(([hook]) => [
      { ...hook, action: Action.ActionStageMove, subject: 'Basket', command: 'Review → Done' },
    ]);
    await fixture.whenStable();
    expect(host.querySelector('.title')!.textContent).toContain(
      'Move the task Basket to another stage?',
    );
    expect(host.querySelector('pre')!.textContent).toBe('Review → Done');
  });
});

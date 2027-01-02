import { Component, signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TaskStatus } from '@backend/domain';
import type { AwaitedAnswer } from '@backend/features/conversations';
import { Decision, type Exit } from '@backend/features/sandboxexits';
import { ToastStore } from '@core/notifications/toast-store';
import { SandboxExitsStore } from '@core/workspace/sandbox-exits-store';
import { AGENT_CONVERSATIONS } from '../agent-conversations';
import type { FactoryTask } from '../factory-task';
import { QuestionsStore } from '../questions-store';
import { TaskQuestions } from './task-questions';

@Component({
  imports: [TaskQuestions],
  template: `
    <app-task-questions [entry]="entry()" [requestTemplate]="request" />
    <ng-template #request let-request let-answer="answer" let-release="release">
      <button class="allow" (click)="answer({ allow: true })">{{ request.tool.name }}</button>
      <button class="release" (click)="release()">Release</button>
    </ng-template>
  `,
})
class Host {
  readonly entry = signal({
    task: { id: 'task', status: TaskStatus.TaskStatusIdle, worktreePath: '/work' },
  } as FactoryTask);
}

describe('TaskQuestions', () => {
  let awaited: Partial<AwaitedAnswer>[] = [];
  const calls: unknown[][] = [];
  const exits = signal<Partial<Exit>[]>([]);
  const decide = vi.fn();
  const openTerminal = vi.fn();
  let fixture: ComponentFixture<Host>;
  let store: QuestionsStore;

  beforeEach(() => {
    calls.length = 0;
    exits.set([]);
    vi.stubGlobal('_wails', {});
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      const values = JSON.parse(String(options?.body)).args.args as unknown[];
      if (values.length > 0) {
        calls.push(values);
        return Response.json(null);
      }
      return Response.json(awaited);
    });
    TestBed.configureTestingModule({
      providers: [
        { provide: ToastStore, useValue: { showFailure: vi.fn() } },
        { provide: AGENT_CONVERSATIONS, useValue: { open: vi.fn(), openTerminal } },
        { provide: SandboxExitsStore, useValue: { exits, showIn: vi.fn(), decide } },
      ],
    });
    store = TestBed.inject(QuestionsStore);
    fixture = TestBed.createComponent(Host);
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  async function show(...answers: Partial<AwaitedAnswer>[]): Promise<HTMLElement> {
    awaited = answers.map((answer) => ({ taskId: 'task', terminalId: 'agent', ...answer }));
    await store.check();
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  it('trusts the project at a click, once', async () => {
    const host = await show({ asksForTrust: true });
    host.querySelector<HTMLElement>('.primary')!.click();
    fixture.detectChanges();
    expect(host.querySelector('.card')).toBeNull();
    await vi.waitFor(() => expect(calls).toEqual([['task', 'agent']]));
  });

  it('answers a menu of the terminal', async () => {
    const options = [
      { label: 'Yes', detail: '' },
      { label: 'No', detail: '' },
    ];
    const host = await show({
      menu: { question: 'Go on?', options, selected: 0, asksPermission: false },
    });
    host.querySelectorAll<HTMLElement>('.option')[1].click();
    await vi.waitFor(() => expect(calls).toEqual([['task', 'agent', 'Go on?', 1]]));
  });

  it('answers a permission of the terminal without sending to it', async () => {
    const question = 'Allow api.github.com in the sandbox?';
    const options = ['always', 'this session', 'deny'].map((label) => ({ label, detail: '' }));
    const host = await show({ menu: { question, options, selected: 0, asksPermission: true } });
    expect(host.textContent).not.toContain('Answer in the terminal');
    const buttons = host.querySelectorAll<HTMLElement>('app-terminal-permission button');
    expect(buttons).toHaveLength(3);
    buttons[2].click();
    await vi.waitFor(() => expect(calls).toEqual([['task', 'agent', question, 2]]));
  });

  it('answers a request through the template of the chat', async () => {
    const request = { id: 'request', terminalId: 'agent', tool: { name: 'Bash' } };
    const host = await show({ requests: [request] as AwaitedAnswer['requests'] });
    host.querySelector<HTMLElement>('.allow')!.click();
    await vi.waitFor(() => expect(calls).toEqual([['request', { allow: true }]]));
  });

  it('shows the terminal of the task for a request the user answers there', async () => {
    const request = { id: 'request', terminalId: 'agent', tool: { name: 'Bash' } };
    const host = await show({ requests: [request] as AwaitedAnswer['requests'] });
    host.querySelector<HTMLElement>('.release')!.click();
    expect(openTerminal).toHaveBeenCalledExactlyOnceWith('task');
  });

  it('shows nothing of another task', async () => {
    const host = await show({ taskId: 'other', asksForTrust: true });
    expect(host.querySelector('.card')).toBeNull();
  });

  it('asks for a command outside the sandbox here rather than in the terminal', async () => {
    exits.set([
      { id: 'exit', taskId: 'task', command: 'docker ps', directory: '.' },
      { id: 'elsewhere', taskId: 'other', command: 'ls', directory: '.' },
    ]);
    fixture.componentInstance.entry.update((entry) => ({
      ...entry,
      task: { ...entry.task, status: TaskStatus.TaskStatusWaitingForInput },
    }));
    const host = await show();
    expect(host.querySelectorAll('app-sandbox-exit-card')).toHaveLength(1);
    expect(host.querySelector('.card')).toBeNull();
    host.querySelector<HTMLElement>('app-sandbox-exit-card .primary')!.click();
    expect(decide).toHaveBeenCalledWith('exit', Decision.DecisionOnce);
  });
});

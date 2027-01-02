import { Component, signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Task } from '@backend/domain';
import {
  Act,
  CheckResult,
  MoveResult,
  Mover,
  type HistoryFilter,
  type PastMoves,
  type TaskMove,
} from '@backend/features/workflows';
import { AgentsStore } from '@core/workspace/agents-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { FactoryHistoryStore, UNKNOWN_AGENT } from '../factory-history-store';
import { FactoryStore } from '../factory-store';
import type { FactoryTask } from '../factory-task';
import { FactoryViewStore } from '../factory-view-store';
import { workflowFrom, WORKFLOW_TEMPLATES } from '../workflow-templates';
import { FactoryHistory } from './factory-history';

const simple = { ...workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text), id: 'simple' };
const tasks = [
  { id: 'login', title: 'Fix login', projectId: 'shop' },
  { id: 'apart', title: 'Write the notes', projectId: 'shop' },
] as Task[];
const entry = { task: tasks[0], workflowId: 'simple', stage: simple.stages![0] } as FactoryTask;

const move = (id: number, fields: Partial<TaskMove> = {}) =>
  ({
    id,
    workflowId: 'simple',
    fromStageId: 'build',
    fromStage: 'Build',
    toStageId: 'build',
    toStage: 'Build',
    movedAt: new Date(Date.UTC(2026, 11, 1, 9, id)).toISOString(),
    movedBy: Mover.MoverChecks,
    checks: CheckResult.CheckFailed,
    base: null,
    act: Act.$zero,
    agent: '',
    report: '',
    output: '',
    ...fields,
  }) as TaskMove;

@Component({
  imports: [FactoryHistory],
  template: `
    <app-factory-history [textTemplate]="text" />
    <ng-template #text let-text
      ><em>{{ text }}</em></ng-template
    >
  `,
})
class Host {}

describe('FactoryHistory', () => {
  let past: PastMoves;
  let details: TaskMove[];
  let fixture: ComponentFixture<Host>;
  let store: FactoryHistoryStore;
  const asked: HistoryFilter[] = [];
  const factory = {
    workflows: signal([simple]),
    workflow: signal(simple),
    tasks: signal([entry]),
    selected: signal<FactoryTask | undefined>(undefined),
    editing: signal(false),
    entryOf: (id: string) => (id === 'login' ? entry : undefined),
    showTask: vi.fn(),
    finishEditing: vi.fn(),
  };
  const host = () => fixture.nativeElement as HTMLElement;
  const rows = () =>
    [...host().querySelectorAll('tbody .line')].map((row) =>
      row.textContent
        .replace(/\p{Co}/gu, '')
        .replace(/\s+/g, ' ')
        .trim(),
    );
  const button = (name: string) =>
    [...host().querySelectorAll('button')].find((each) => each.textContent.includes(name))!;

  beforeEach(async () => {
    asked.length = 0;
    vi.clearAllMocks();
    past = {
      moves: [
        { taskId: 'login', move: move(4, { agent: 'codex' }), detailed: true },
        { taskId: 'login', move: move(3, { agent: 'codex' }), detailed: true },
        {
          taskId: 'apart',
          move: move(2, { toStageId: 'review', toStage: 'Review', checks: CheckResult.$zero }),
          detailed: false,
        },
        {
          taskId: 'gone',
          move: move(1, { movedBy: Mover.MoverUser, act: Act.ActTaken }),
          detailed: false,
        },
      ],
      more: true,
      taskIds: ['apart', 'gone', 'login'],
      agents: ['', 'codex'],
    };
    details = [
      move(3, { report: 'It is <b onclick="alert(1)">done</b>', output: 'first red' }),
      move(4, { output: 'second red' }),
    ];
    vi.stubGlobal('_wails', {});
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      const [value] = JSON.parse(String(options?.body)).args.args;
      if (typeof value === 'object') {
        asked.push(value);
        return Response.json(past);
      }
      return Response.json(value === 'login' ? details : []);
    });
    TestBed.configureTestingModule({
      providers: [
        { provide: FactoryStore, useValue: factory },
        { provide: TasksStore, useValue: { tasks: signal(tasks) } },
        { provide: ProjectsStore, useValue: { find: () => ({ name: 'shop' }) } },
        { provide: AgentsStore, useValue: { displayName: (id: string) => id.toUpperCase() } },
      ],
    });
    store = TestBed.inject(FactoryHistoryStore);
  });
  afterEach(() => {
    fixture?.destroy();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  async function show(): Promise<void> {
    fixture = TestBed.createComponent(Host);
    await settled();
  }
  async function settled(): Promise<void> {
    for (let turn = 0; turn < 4; turn++) {
      await new Promise((resolve) => setTimeout(resolve));
      await fixture.whenStable();
    }
  }

  it('tells what happened, to whom, and plainly what is not known', async () => {
    await show();
    const [repeated, apart, gone] = rows();
    expect(repeated).toContain('Fix login');
    expect(repeated).toContain('2 times');
    expect(repeated).toContain('CODEX');
    expect(apart).toContain('Not in the factory');
    expect(apart).toContain('Moved to Review');
    expect(gone).toContain('Deleted task');
    expect(gone).toContain('Taken over');
    expect(gone).toContain('Not known');
  });

  it('shows the task of a line, and has no button for one that is not there', async () => {
    await show();
    button('Fix login').click();
    expect(factory.showTask).toHaveBeenCalledExactlyOnceWith(entry);
    expect(host().querySelectorAll('.link')).toHaveLength(1);
  });

  it('names the workflow only when the lines come from several', async () => {
    const other = { ...simple, id: 'other', name: 'Plan first' };
    factory.workflows.set([simple, other]);
    await show();
    expect(host().querySelector('.place')!.textContent).toBe('shop');
    const moved = { ...past.moves![2].move, workflowId: 'other' };
    past = { ...past, moves: [past.moves![0], { ...past.moves![2], move: moved }] };
    await store.read();
    await settled();
    const places = [...host().querySelectorAll('.place')].map((each) => each.textContent);
    expect(places).toEqual([`shop · ${simple.name}`, 'shop · Plan first · Not in the factory']);
    factory.workflows.set([simple]);
  });

  it('marks the lines of the task beside, and names none once filtered on one', async () => {
    factory.selected.set(entry);
    await show();
    expect(host().querySelectorAll('.shown')).toHaveLength(1);
    expect(host().querySelector('.link')!.getAttribute('title')).toBe('Fix login');
    past = { ...past, moves: past.moves!.slice(0, 2) };
    store.taskId.set('login');
    await settled();
    expect(host().querySelector('.shown, .task')).toBeNull();
    expect([...host().querySelectorAll('th')].map((each) => each.textContent.trim())).toEqual([
      'Time',
      'Event',
      'By',
      'Agent',
    ]);
    host().querySelector<HTMLButtonElement>('button.what')!.click();
    await settled();
    expect(host().querySelector('.details td')!.getAttribute('colspan')).toBe('4');
    factory.selected.set(undefined);
  });

  it('unfolds a line on its reports and outputs, without running them', async () => {
    await show();
    const unfold = host().querySelector<HTMLButtonElement>('button.what')!;
    expect(unfold.getAttribute('aria-expanded')).toBe('false');
    unfold.click();
    await settled();
    expect(unfold.getAttribute('aria-expanded')).toBe('true');
    const outputs = [...host().querySelectorAll('.details pre')].map((each) => each.textContent);
    expect(outputs).toEqual(['second red', 'first red']);
    expect(host().querySelector('.details em')!.textContent).toContain('<b onclick="alert(1)">');
    expect(host().querySelector('.details [onclick]')).toBeNull();
    unfold.click();
    await settled();
    expect(host().querySelector('.details')).toBeNull();
  });

  it('reads again with each filter, and from the start', async () => {
    await show();
    button('Show older events').click();
    await settled();
    expect(asked.map(({ limit }) => limit)).toEqual([100, 200]);
    store.agent.set(UNKNOWN_AGENT);
    store.result.set(MoveResult.MoveFailed);
    await settled();
    expect(asked.at(-1)).toEqual({
      taskId: '',
      agent: '',
      agentUnknown: true,
      result: 'failed',
      limit: 100,
    });
    store.agent.set('codex');
    await settled();
    expect(asked.at(-1)).toMatchObject({ agent: 'codex', agentUnknown: false });
  });

  it('opens on one task, and clears its filters', async () => {
    store.agent.set('codex');
    store.showTask('login');
    expect(TestBed.inject(FactoryViewStore).historyShown()).toBe(true);
    await show();
    expect(asked).toEqual([
      { taskId: 'login', agent: '', agentUnknown: false, result: '', limit: 100 },
    ]);
    expect(host().querySelector('.filters .current')!.textContent).toBe('Fix login');
    button('Clear the filters').click();
    await settled();
    expect(asked.at(-1)!.taskId).toBe('');
  });

  it('tells an empty history from filters that keep nothing', async () => {
    past = { ...past, moves: [], more: false };
    await show();
    expect(host().textContent).toContain('No history yet');
    store.result.set(MoveResult.MoveCut);
    await settled();
    expect(host().textContent).toContain('Nothing matches these filters');
    expect(host().querySelector('table')).toBeNull();
  });

  it('keeps the last reading when an earlier one ends after it', async () => {
    await show();
    let finish = (_: Response): void => undefined;
    vi.mocked(fetch).mockReturnValueOnce(new Promise((resolve) => (finish = resolve)));
    const slow = store.read();
    await store.read();
    finish(Response.json({ ...past, moves: [] }));
    await slow;
    expect(store.past()!.moves).toHaveLength(4);
  });
});

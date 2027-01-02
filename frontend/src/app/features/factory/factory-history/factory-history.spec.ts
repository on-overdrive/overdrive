import { Component, signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Task } from '@backend/domain';
import {
  Act,
  CheckResult,
  MoveResult,
  Mover,
  type HistoryChoices,
  type HistoryFilter,
  type HistoryPage,
  type MoveKind,
  type PastLine,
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

const kind = (fields: Partial<MoveKind> = {}) =>
  ({
    workflowId: 'simple',
    fromStageId: 'build',
    fromStage: 'Build',
    toStageId: 'build',
    toStage: 'Build',
    movedBy: Mover.MoverChecks,
    checks: CheckResult.CheckFailed,
    act: Act.$zero,
    agent: '',
    ...fields,
  }) as MoveKind;
const event = (id: number) => ({
  id,
  movedAt: new Date(Date.UTC(2026, 11, 1, 9, id)).toISOString(),
  files: [],
});
const line = (taskId: string, ids: number[], of: MoveKind, detailed = false): PastLine => ({
  taskId,
  kind: of,
  events: ids.map(event),
  detailed,
  reported: false,
});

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
  let past: HistoryPage;
  let choices: HistoryChoices;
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
      lines: [
        line('login', [4, 3], kind({ agent: 'codex' }), true),
        line(
          'apart',
          [2],
          kind({ toStageId: 'review', toStage: 'Review', checks: CheckResult.$zero }),
        ),
        line(
          'gone',
          [1],
          kind({ movedBy: Mover.MoverUser, act: Act.ActTaken, checks: CheckResult.$zero }),
        ),
      ],
      page: 1,
      pages: 1,
      reading: 7,
    };
    choices = {
      taskIds: ['apart', 'gone', 'login'],
      workflowIds: ['simple'],
      agents: ['', 'codex'],
      kinds: past.lines!.map((each) => each.kind),
    };
    details = [
      { id: 3, report: 'It is <b onclick="alert(1)">done</b>', output: 'first red' },
      { id: 4, report: '', output: 'second red' },
    ] as TaskMove[];
    vi.stubGlobal('_wails', {});
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      const [value] = JSON.parse(String(options?.body)).args.args;
      if (typeof value === 'object') {
        asked.push(value);
        return Response.json({ ...past, page: value.page });
      }
      if (value === undefined) {
        return Response.json(choices);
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
    vi.useRealTimers();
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
    const [first, apart] = past.lines!;
    past = { ...past, lines: [first, { ...apart, kind: { ...apart.kind, workflowId: 'other' } }] };
    choices.workflowIds = ['simple', 'other'];
    await store.read();
    await settled();
    const places = [...host().querySelectorAll('.place')].map((each) => each.textContent);
    expect(places).toEqual([`shop · ${simple.name}`, 'shop · Plan first · Not in the factory']);
    factory.workflows.set([simple]);
  });

  it('marks the lines of the task beside, and names none once filtered on one', async () => {
    factory.selected.set(entry);
    await show();
    expect(host().querySelectorAll('tbody.shown')).toHaveLength(1);
    expect(host().querySelector('.link')!.getAttribute('title')).toBe('Fix login');
    past = { ...past, lines: past.lines!.slice(0, 1) };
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

  const nextPage = () => host().querySelector<HTMLButtonElement>('nav button:last-child')!;

  it('turns the pages of one reading, and goes back to the first with each filter', async () => {
    past.pages = 3;
    await show();
    expect(host().querySelector('nav')!.textContent).toContain('Page 1 of 3');
    nextPage().click();
    await settled();
    expect(host().querySelector('nav')!.textContent).toContain('Page 2 of 3');
    expect(asked.map(({ page, reading }) => [page, reading])).toEqual([
      [1, 0],
      [2, 7],
    ]);
    store.agent.set(UNKNOWN_AGENT);
    store.result.set(MoveResult.MoveFailed);
    await settled();
    expect(asked.at(-1)).toEqual({
      taskId: '',
      agent: '',
      agentUnknown: true,
      result: 'failed',
      search: { text: '', taskIds: [], kinds: [] },
      page: 1,
      reading: 0,
    });
    store.agent.set('codex');
    await settled();
    expect(asked.at(-1)).toMatchObject({ agent: 'codex', agentUnknown: false });
  });

  it('keeps the page where the user reads it when something happens', async () => {
    past.pages = 3;
    await show();
    await store.readAgain();
    expect(asked.at(-1)).toMatchObject({ page: 1, reading: 0 });
    await store.turnTo(3);
    await store.readAgain();
    expect(asked.at(-1)).toMatchObject({ page: 3, reading: 7 });
    await settled();
    // At the end, the button keeps the focus and does nothing.
    expect(nextPage().getAttribute('aria-disabled')).toBe('true');
    const count = asked.length;
    nextPage().click();
    await settled();
    expect(asked).toHaveLength(count);
  });

  it('has no pages to turn when one is enough', async () => {
    await show();
    expect(host().querySelector('nav')).toBeNull();
  });

  const field = () => host().querySelector<HTMLInputElement>('input[type=search]')!;
  function type(text: string): void {
    field().value = text;
    field().dispatchEvent(new Event('input'));
    TestBed.tick();
  }

  it('searches once the user stops typing, by what shows, and from the first page', async () => {
    past.pages = 3;
    await show();
    await store.turnTo(2);
    vi.useFakeTimers();
    const count = asked.length;
    for (const text of ['Fix', 'Fix lo', 'fix login ']) {
      type(text);
      await vi.advanceTimersByTimeAsync(200);
    }
    expect(asked).toHaveLength(count);
    await vi.advanceTimersByTimeAsync(60);
    expect(asked).toHaveLength(count + 1);
    expect(asked.at(-1)).toMatchObject({
      search: { text: 'fix login', taskIds: ['login'], kinds: [] },
      page: 1,
      reading: 0,
    });
  });

  it('never shows the answer of an older search', async () => {
    await show();
    let finish = (_: Response): void => undefined;
    store.typed.set('old');
    vi.mocked(fetch)
      .mockResolvedValueOnce(Response.json(choices))
      .mockReturnValueOnce(new Promise((resolve) => (finish = resolve)));
    const slow = store.read();
    await new Promise((resolve) => setTimeout(resolve));
    // The next search is typed, and not asked yet.
    store.typed.set('older');
    finish(Response.json({ ...past, lines: [] }));
    await slow;
    expect(store.page()!.lines).toHaveLength(3);
  });

  it('clears the search with Escape or its button, and leaves an empty field alone', async () => {
    await show();
    type('login');
    await settled();
    const escape = () => new KeyboardEvent('keydown', { key: 'Escape', cancelable: true });
    const first = escape();
    field().dispatchEvent(first);
    await settled();
    expect([field().value, store.typed(), first.defaultPrevented]).toEqual(['', '', true]);
    const second = escape();
    field().dispatchEvent(second);
    expect(second.defaultPrevented).toBe(false);
    type('login');
    await settled();
    host().querySelector<HTMLButtonElement>('[aria-label="Clear the search"]')!.click();
    await settled();
    expect(field().value).toBe('');
    expect(document.activeElement === field() || !field().isConnected).toBe(true);
    expect(host().querySelector('[aria-label="Clear the search"]')).toBeNull();
  });

  it('tells a line that was found by its report', async () => {
    past.lines![1].reported = true;
    await show();
    expect(rows().map((row) => row.includes('Found in the report'))).toEqual([false, true, false]);
  });

  it('opens on one task, and clears its filters', async () => {
    store.agent.set('codex');
    store.showTask('login');
    expect(TestBed.inject(FactoryViewStore).historyShown()).toBe(true);
    await show();
    expect(asked).toHaveLength(1);
    expect(asked[0]).toMatchObject({ taskId: 'login', agent: '', result: '', page: 1 });
    expect(host().querySelector('.filters .current')!.textContent).toBe('Fix login');
    button('Clear the filters').click();
    await settled();
    expect(asked.at(-1)!.taskId).toBe('');
  });

  it('tells an empty history from filters that keep nothing', async () => {
    past = { ...past, lines: [] };
    await show();
    expect(host().textContent).toContain('No history yet');
    store.result.set(MoveResult.MoveCut);
    await settled();
    expect(host().textContent).toContain('Nothing matches');
    expect(host().querySelector('table')).toBeNull();
  });

  it('keeps the last reading when an earlier one ends after it', async () => {
    await show();
    let finish = (_: Response): void => undefined;
    vi.mocked(fetch).mockReturnValueOnce(new Promise((resolve) => (finish = resolve)));
    const slow = store.read();
    await store.read();
    finish(Response.json({ ...choices, taskIds: [] }));
    await slow;
    expect(store.choices()!.taskIds).toHaveLength(3);
  });
});

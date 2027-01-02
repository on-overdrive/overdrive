import { Component, signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TaskStatus, type Task } from '@backend/domain';
import type { LastWords } from '@backend/features/conversations';
import type { PullRequest } from '@backend/features/reviews';
import {
  CheckResult,
  HoldReason,
  Mover,
  Owner,
  TestListState,
  type Hold,
  type TaskMove,
  type TestList,
} from '@backend/features/workflows';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { SandboxExitsStore } from '@core/workspace/sandbox-exits-store';
import { FactoryStore } from '../factory-store';
import { factoryTask, withTests, type FactoryTask } from '../factory-task';
import { FactoryViewStore } from '../factory-view-store';
import { NewTasks } from '../new-tasks';
import { QuestionsStore } from '../questions-store';
import { TaskDescriptions } from '../task-descriptions';
import { TestListsStore } from '../test-lists-store';
import { TestReturns } from '../test-returns';
import { workflowFrom, WORKFLOW_TEMPLATES } from '../workflow-templates';
import { TaskDetails } from './task-details';

const workflow = (index: number, id: string) => ({
  ...workflowFrom(WORKFLOW_TEMPLATES[index], (text) => text),
  id,
});
const simple = workflow(0, 'simple');
const PATH = '/Users/me/shop.worktrees/login';
/** The methods of the backend the details call, as the bindings number them. */
const LAST_WORDS = 2533414485;
const TAKES_MESSAGES = 3634376250;
const MOVES = 628977284;

@Component({
  imports: [TaskDetails],
  template: `
    <app-task-details [entry]="entry()" [textTemplate]="text" />
    <ng-template #text let-text>{{ text }}</ng-template>
  `,
})
class Host {
  readonly entry = signal({} as FactoryTask);
}

describe('TaskDetails', () => {
  const store = {
    workflow: signal(simple),
    workflows: signal([simple]),
    selected: signal<FactoryTask | undefined>(undefined),
    editing: signal(false),
    showStage: vi.fn(),
    assign: vi.fn(),
    resume: vi.fn(),
    moveTask: vi.fn(),
    changeWorkflow: vi.fn(),
    cancelChecks: vi.fn(),
  };
  const returns = { stageOf: () => simple.stages![0], send: vi.fn(), sending: signal(false) };
  const pullRequest = signal<Partial<PullRequest> | undefined>(undefined);
  const list = signal<Partial<TestList> | undefined>(undefined);
  const asked = signal<object[]>([]);
  let moves: Partial<TaskMove>[];
  let words: Partial<LastWords>;
  let takesMessages: boolean;
  let readings: number;
  let fixture: ComponentFixture<Host>;
  const host = () => fixture.nativeElement as HTMLElement;
  /** The words of an element, without the glyphs of its icons. */
  const label = (element: Element) =>
    element.textContent
      .replace(/\p{Co}/gu, '')
      .replace(/\s+/g, ' ')
      .trim();
  const button = (name: string) =>
    [...host().querySelectorAll('button')].find((found) => label(found).includes(name));
  const mains = () => [...host().querySelectorAll('.primary')].map(label);
  const field = () => host().querySelector<HTMLTextAreaElement>('app-task-message textarea');
  const message = () => host().querySelector('app-excerpt');

  beforeEach(() => {
    moves = [];
    words = { supported: true, text: '' };
    takesMessages = true;
    pullRequest.set(undefined);
    list.set(undefined);
    asked.set([]);
    store.workflows.set([simple]);
    store.selected.set(undefined);
    vi.clearAllMocks();
    vi.stubGlobal('_wails', {});
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      switch (JSON.parse(String(options?.body)).args.methodID) {
        case LAST_WORDS:
          readings++;
          return Response.json({
            revision: '1',
            changed: true,
            text: '',
            toolUnderWay: false,
            ...words,
          });
        case TAKES_MESSAGES:
          return Response.json(takesMessages);
        case MOVES:
          return Response.json(moves);
        default:
          return Response.json(null);
      }
    });
    TestBed.configureTestingModule({
      providers: [
        { provide: FactoryStore, useValue: store },
        { provide: NewTasks, useValue: { projects: () => [] } },
        { provide: TestReturns, useValue: returns },
        { provide: TestListsStore, useValue: { listOf: () => list(), read: vi.fn() } },
        { provide: QuestionsStore, useValue: { of: () => asked() } },
        { provide: SandboxExitsStore, useValue: { exits: signal([]), showIn: vi.fn() } },
        {
          provide: ReviewsStore,
          useValue: { reviewOf: () => ({ pullRequest: pullRequest() }) },
        },
      ],
    });
  });
  afterEach(() => {
    fixture.destroy();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  const entry = (
    stageId: string,
    owner = Owner.$zero,
    hold?: HoldReason,
    status = TaskStatus.TaskStatusIdle,
    checking = false,
  ): FactoryTask =>
    factoryTask(
      { id: 'task', title: 'Fix login', branch: 'fix/login', status, worktreePath: PATH } as Task,
      [simple],
      { taskId: 'task', workflowId: 'simple', stageId, owner },
      '',
      false,
      checking,
      hold ? ({ reason: hold, detail: '' } as Hold) : undefined,
    )!;

  async function show(shown: FactoryTask): Promise<void> {
    readings = 0;
    store.selected.set(shown);
    fixture = TestBed.createComponent(Host);
    fixture.componentInstance.entry.set(shown);
    fixture.detectChanges();
    await vi.waitFor(() => expect(readings).toBeGreaterThan(0));
    for (let turn = 0; turn < 3; turn++) {
      await new Promise((resolve) => setTimeout(resolve));
      fixture.detectChanges();
    }
  }
  const menu = () => {
    host().querySelector<HTMLElement>('[aria-label="More actions"]')!.click();
    return TestBed.inject(ContextMenuStore).menu()!.items;
  };

  it('shows the question of a stalled agent and a field to answer, without a button', async () => {
    words.text = 'Should I round down?';
    await show(entry('build', Owner.$zero, HoldReason.HoldTurnEnded));
    expect(label(message()!)).toBe('Should I round down?');
    expect(field()!.placeholder).toBe('Answer the agent…');
    expect(mains()).toEqual([]);
    expect(host().textContent).not.toContain('ended its turn');
    expect(menu().map((item) => item.label)).toContain('Continue');
  });

  it('has an agent that asked nothing continue', async () => {
    words.text = 'I stop here.';
    await show(entry('build', Owner.$zero, HoldReason.HoldStopped));
    expect(mains()).toEqual(['Continue']);
    button('Continue')!.click();
    expect(store.resume).toHaveBeenCalledOnce();
    expect(menu().map((item) => item.label)).not.toContain('Continue');
  });

  it('tells the state of a task whose agent cannot be read', async () => {
    words = { supported: false };
    await show(entry('build', Owner.$zero, HoldReason.HoldTurnEnded));
    expect(message()).toBeNull();
    expect(label(host().querySelector('.sentence')!)).toBe(
      'Its agent ended its turn without finishing this stage',
    );
    expect(mains()).toEqual(['Continue']);
  });

  it('offers no field to an agent that only takes messages in its terminal', async () => {
    words = { supported: false };
    takesMessages = false;
    await show(entry('build', Owner.$zero, undefined, TaskStatus.TaskStatusRunning));
    expect(field()).toBeNull();
    expect(host().textContent).toContain('This agent only takes messages in its terminal');
  });

  it.each([
    ['paused work', HoldReason.HoldPaused, false, 'paused for now', 'Continue'],
    ['interrupted checks', HoldReason.HoldInterrupted, false, 'Overdrive closed', 'Continue'],
    ['running checks', undefined, true, 'The checks of its project run', 'Cancel the checks'],
  ])('keeps the sentence and the action of %s', async (_, hold, checking, sentence, action) => {
    words.text = 'Should I go on?';
    await show(entry('build', Owner.$zero, hold, TaskStatus.TaskStatusIdle, checking));
    expect(label(host().querySelector('.sentence')!)).toContain(sentence);
    expect(button(action)).toBeDefined();
    expect(message()).toBeNull();
    expect(field()).toBeNull();
  });

  it('shows what an agent at work says, and no button', async () => {
    words.text = 'I look at the cart.';
    await show(entry('build', Owner.$zero, undefined, TaskStatus.TaskStatusRunning));
    expect(label(message()!)).toBe('I look at the cart.');
    expect(field()).not.toBeNull();
    expect(host().querySelector('app-task-next')).toBeNull();
  });

  it('answers a question in words', async () => {
    words.text = 'Should I round down?';
    await show(entry('build', Owner.$zero, undefined, TaskStatus.TaskStatusWaitingForInput));
    expect(field()).not.toBeNull();
    expect(button('Answer in the terminal')).toBeUndefined();
  });

  it('never answers with a message what may be a permission', async () => {
    words = { supported: true, text: 'I clean the folder.', toolUnderWay: true };
    await show(entry('build', Owner.$zero, undefined, TaskStatus.TaskStatusWaitingForInput));
    expect(field()).toBeNull();
    expect(button('Answer in the terminal')).toBeDefined();
  });

  it('has no field beside a question that has its own answers', async () => {
    const options = [{ label: 'Yes', detail: '' }];
    asked.set([{ terminalId: 'task:agent', menu: { question: 'Go on?', options } }]);
    await show(entry('build', Owner.$zero, undefined, TaskStatus.TaskStatusRunning));
    expect(host().textContent).toContain('Go on?');
    expect(field()).toBeNull();
  });

  it('leaves the conversation to the chat when it shows', async () => {
    words.text = 'Should I round down?';
    await show(entry('build', Owner.$zero, HoldReason.HoldTurnEnded));
    button('Open the conversation')!.click();
    fixture.detectChanges();
    expect(TestBed.inject(FactoryViewStore).agentChatShown()).toBe(true);
    expect(message()).toBeNull();
    expect(field()).toBeNull();
  });

  it('shows the pull request to merge, with the report of the agent', async () => {
    const report = 'Added a cart';
    const where = { fromStageId: 'build', fromStage: 'Implementation', toStageId: 'build' };
    moves = [{ id: 1, ...where, movedBy: Mover.MoverAgent, checks: CheckResult.$zero, report }];
    pullRequest.set({ number: 7, state: 'open', url: 'https://forge/7' });
    await show(entry('build', Owner.OwnerHuman));
    expect(mains()).toEqual(['Open the pull request']);
    expect(label(host().querySelector('app-task-next p')!)).toBe('#7 Opened');
    expect(label(message()!)).toBe(report);
    expect(field()).toBeNull();
    expect(menu().map((item) => item.label)).not.toContain('Open the pull request');
  });

  it('puts the cases in the place of the message, with one button', async () => {
    words.text = 'All done.';
    const test = { id: 1, action: 'Empty the cart', expected: 'No discount' };
    list.set({ state: TestListState.TestsWritten, cases: [test] as TestList['cases'] });
    await show(withTests(entry('review'), { text: '1/1', total: 1, checked: 1, failed: 1 }));
    expect(host().textContent).toContain('Empty the cart');
    expect(message()).toBeNull();
    expect(field()).toBeNull();
    expect(mains()).toEqual(['Send the failing cases to Implementation']);
    button('Send the failing cases')!.click();
    expect(returns.send).toHaveBeenCalledOnce();
  });

  it('moves a task whose cases pass, and keeps the way back in its menu', async () => {
    await show(withTests(entry('review'), { text: '3/3', total: 3, checked: 3, failed: 0 }));
    expect(mains()).toEqual(['Move to Done']);
    button('Move to Done')!.click();
    expect(store.moveTask).toHaveBeenCalledExactlyOnceWith(expect.anything(), 'done');
    const stages = menu().find((item) => item.label === 'Move to')!.items!;
    expect(stages.map(({ label: name, hint }) => [name, hint])).toEqual([
      ['Implementation', 'changes'],
    ]);
  });

  it('asks nothing of a task that is done', async () => {
    words.text = 'Merged and cleaned up.';
    await show(entry('done'));
    expect(label(message()!)).toBe('Merged and cleaned up.');
    expect(host().querySelector('app-task-next')).toBeNull();
    expect(field()).toBeNull();
  });

  it('keeps the rest in its menu', async () => {
    store.workflows.set([simple, workflow(2, 'bugs')]);
    await show(entry('review'));
    const items = menu();
    expect(items.map((item) => item.label).filter(Boolean)).toEqual([
      'Rename',
      'Add a description',
      'Open the task',
      'Copy the name of the branch',
      'Move to',
      'Move to the workflow',
      'Give it to the agent',
      'Remove from the factory',
      'Delete the worktree…',
    ]);
    items.find((item) => item.label === 'Move to the workflow')!.items![0].run!();
    expect(store.changeWorkflow).toHaveBeenCalledOnce();
    items[1].run!();
    expect(TestBed.inject(TaskDescriptions).editing()).toBe(true);
    items[0].run!();
    fixture.detectChanges();
    expect(host().querySelector('app-task-title input')).not.toBeNull();
  });

  it('tells what a move leaves behind, beside its button and its menu', async () => {
    await show(withTests(entry('review'), { text: '1/3', total: 3, checked: 1, failed: 1 }));
    const stages = menu().find((item) => item.label === 'Move to')!.items!;
    expect(stages.map(({ label: name, hint }) => [name, hint])).toEqual([
      ['Implementation', 'changes'],
      ['Done', 'Not checked: 2 · Failing: 1'],
    ]);
  });

  it('names the folder of the worktree, its path at hand, and nothing without one', async () => {
    const shown = entry('build');
    await show(shown);
    const folder = host().querySelector('.folder')!;
    expect(label(folder)).toBe('login');
    expect(folder.getAttribute('title')).toBe(PATH);
    fixture.componentInstance.entry.set({ ...shown, task: { ...shown.task, worktreePath: '' } });
    fixture.detectChanges();
    expect(host().querySelector('.folder, [aria-label="Copy the path"]')).toBeNull();
  });
});

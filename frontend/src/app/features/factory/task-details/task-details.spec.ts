import { Component, signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TaskStatus, type Task } from '@backend/domain';
import type { LastWords } from '@backend/features/conversations';
import type { PullRequest, Repository } from '@backend/features/reviews';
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
import { ToastStore } from '@core/notifications/toast-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SandboxExitsStore } from '@core/workspace/sandbox-exits-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { AGENT_CONVERSATIONS } from '../agent-conversations';
import { FactoryStore } from '../factory-store';
import { factoryTask, withTests, type FactoryTask } from '../factory-task';
import { FactoryViewStore } from '../factory-view-store';
import { NewTasks } from '../new-tasks';
import { QuestionsStore } from '../questions-store';
import { TaskChanges } from '../task-changes';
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
  const conversations = { open: vi.fn(), openTerminal: vi.fn() };
  const pullRequest = signal<Partial<PullRequest> | undefined>(undefined);
  const repository = signal<Partial<Repository>>({});
  const list = signal<Partial<TestList> | undefined>(undefined);
  const asked = signal<object[]>([]);
  const changed = signal<boolean | undefined>(true);
  const read = vi.fn(async () => true);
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
  /** What the foot says over its buttons. */
  const why = () => label(host().querySelector('app-task-foot p') ?? document.createElement('p'));
  const foot = () => [...host().querySelectorAll('app-task-foot button')].map(label);

  beforeEach(() => {
    moves = [];
    words = { supported: true, text: '' };
    takesMessages = true;
    pullRequest.set(undefined);
    repository.set({ provider: 'github', host: 'github.com' });
    list.set(undefined);
    asked.set([]);
    changed.set(true);
    store.workflows.set([simple]);
    store.workflow.set(simple);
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
        { provide: AGENT_CONVERSATIONS, useValue: conversations },
        { provide: NewTasks, useValue: { projects: () => [] } },
        { provide: TestReturns, useValue: returns },
        { provide: TaskChanges, useValue: { of: () => changed(), read } },
        { provide: TestListsStore, useValue: { listOf: () => list(), read: vi.fn() } },
        { provide: QuestionsStore, useValue: { of: () => asked() } },
        { provide: SandboxExitsStore, useValue: { exits: signal([]), showIn: vi.fn() } },
        {
          provide: ReviewsStore,
          useValue: {
            reviewOf: () => ({ pullRequest: pullRequest(), repository: repository() }),
          },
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
    expect(foot()).toEqual(['Open the conversation']);
    expect(menu().map((item) => item.label)).toContain('Have the agent go on');
  });

  it('has an agent that asked nothing go on, and tells why once', async () => {
    words.text = 'I stop here.';
    await show(entry('build', Owner.$zero, HoldReason.HoldStopped));
    expect(mains()).toEqual(['Have the agent go on']);
    expect(foot()).toEqual(['Have the agent go on', 'Open the conversation']);
    expect(why()).toBe('The agent stopped before finishing Implementation');
    expect(host().querySelector('.sentence')).toBeNull();
    button('Have the agent go on')!.click();
    expect(store.resume).toHaveBeenCalledOnce();
    expect(menu().map((item) => item.label)).not.toContain('Have the agent go on');
  });

  it('tells the state of a task whose agent cannot be read', async () => {
    words = { supported: false };
    await show(entry('build', Owner.$zero, HoldReason.HoldTurnEnded));
    expect(message()).toBeNull();
    expect(why()).toBe('The agent ended its turn without finishing Implementation');
    expect(mains()).toEqual(['Have the agent go on']);
  });

  it('offers no field to an agent that only takes messages in its terminal', async () => {
    words = { supported: false };
    takesMessages = false;
    await show(entry('build', Owner.$zero, undefined, TaskStatus.TaskStatusRunning));
    expect(field()).toBeNull();
    expect(host().textContent).toContain('This agent only takes messages in its terminal');
  });

  it.each([
    ['paused work', HoldReason.HoldPaused, false, 'paused for now', 'Have the agent go on now'],
    [
      'an instruction not told',
      HoldReason.HoldNotTold,
      false,
      'did not get its instruction for Implementation',
      'Give the agent its instruction',
    ],
    [
      'interrupted checks',
      HoldReason.HoldInterrupted,
      false,
      'Overdrive closed',
      'Have the agent run the checks again',
    ],
    ['running checks', undefined, true, 'The checks of its project run', 'Stop the checks'],
  ])('keeps the sentence and the action of %s', async (_, hold, checking, sentence, action) => {
    words.text = 'Should I go on?';
    await show(entry('build', Owner.$zero, hold, TaskStatus.TaskStatusIdle, checking));
    expect(why()).toContain(sentence);
    expect(host().querySelector('.sentence')).toBeNull();
    expect(button(action)).toBeDefined();
    expect(message()).toBeNull();
    expect(field() === null).toBe(hold !== HoldReason.HoldNotTold);
  });

  it('shows what an agent at work says, and no button', async () => {
    words.text = 'I look at the cart.';
    await show(entry('build', Owner.$zero, undefined, TaskStatus.TaskStatusRunning));
    expect(label(message()!)).toBe('I look at the cart.');
    expect(field()).not.toBeNull();
    expect(foot()).toEqual(['Open the conversation']);
    expect(why()).toBe('');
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
    expect(why()).toBe('The agent asks something that only its terminal shows');
    expect(mains()).toEqual(['Answer in the terminal']);
    button('Answer in the terminal')!.click();
    expect(conversations.openTerminal).toHaveBeenCalledExactlyOnceWith('task');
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
    TestBed.inject(FactoryViewStore).view.set('chat');
    fixture.detectChanges();
    expect(message()).toBeNull();
    expect(field()).toBeNull();
    expect(foot()).toEqual(['Open the conversation']);
  });

  it.each(['Open the conversation', 'or respond in the conversation'])(
    'leads to the task on screen with “%s”, and keeps what was written',
    async (name) => {
      words.text = 'Should I round down?';
      const first = entry('build', Owner.$zero, HoldReason.HoldTurnEnded);
      const second = { ...first, task: { ...first.task, id: 'second', title: 'Fix logout' } };
      await show(first);
      button(name)!.click();
      expect(conversations.open).toHaveBeenLastCalledWith('task');
      const written = field()!;
      written.value = 'To the nearest cent.';
      written.dispatchEvent(new Event('input'));
      await fixture.whenStable();
      store.selected.set(second);
      fixture.componentInstance.entry.set(second);
      await vi.waitFor(async () => {
        await fixture.whenStable();
        expect(field()?.value).toBe('');
      });
      button(name)!.click();
      expect(conversations.open).toHaveBeenLastCalledWith('second');
      expect(conversations.open).toHaveBeenCalledTimes(2);
      // Gone to the conversation and back, the details are made again.
      fixture.destroy();
      await show(first);
      expect(field()!.value).toBe('To the nearest cent.');
    },
  );

  it('shows the pull request to merge, with the report of the agent', async () => {
    const report = 'Added a cart';
    const where = { fromStageId: 'build', fromStage: 'Implementation', toStageId: 'build' };
    moves = [{ id: 1, ...where, movedBy: Mover.MoverAgent, checks: CheckResult.$zero, report }];
    pullRequest.set({ number: 7, state: 'open', url: 'https://forge/7' });
    await show(entry('build', Owner.OwnerHuman));
    expect(mains()).toEqual(['Open pull request #7 on GitHub']);
    expect(why()).toBe('Pull request #7 is open: merge it to end the task');
    expect(label(message()!)).toBe(report);
    expect(field()).toBeNull();
    expect(menu().map((item) => item.label)).not.toContain('Open the pull request');
    pullRequest.update((found) => ({ ...found, state: 'draft' }));
    repository.set({ provider: '', host: 'forge.example' });
    fixture.detectChanges();
    expect(mains()).toEqual(['Open pull request #7 on forge.example']);
    expect(why()).toContain('#7 is a draft');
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
    expect(mains()).toEqual(['Move the task to Done']);
    expect(why()).toBe('Every case passes: the task can move on');
    button('Move the task to Done')!.click();
    expect(store.moveTask).toHaveBeenCalledExactlyOnceWith(expect.anything(), 'done');
    const stages = menu().find((item) => item.label === 'Move to')!.items!;
    expect(stages.map(({ label: name, hint }) => [name, hint])).toEqual([
      ['Implementation', 'changes'],
    ]);
  });

  it('never asks to review a branch without a change', async () => {
    const shown = entry('review');
    words.text = 'There was nothing to fix.';
    changed.set(false);
    await show(shown);
    expect(mains()).toEqual([]);
    expect(foot()).toEqual(['Move the task to Done', 'Open the conversation']);
    expect(why()).toContain('This branch has no change: write to its agent');
    expect(field()).not.toBeNull();
    expect(host().querySelector('.sentence')).toBeNull();
    const review = menu().find((item) => item.label === 'Review the changes')!;
    expect([review.disabled, review.hint]).toEqual([true, 'No change yet']);
    // The user changes something elsewhere, and comes back.
    read.mockClear();
    changed.set(true);
    window.dispatchEvent(new Event('focus'));
    fixture.detectChanges();
    expect(read).toHaveBeenCalledExactlyOnceWith(shown.task);
    expect(mains()).toEqual(['Review the changes']);
  });

  it('says so in its sentence when several stages may follow', async () => {
    const [build] = simple.stages!;
    const other = { ...build, id: 'other', name: 'Other' };
    const links = [...simple.links!, { fromStageId: 'review', toStageId: 'other', condition: '' }];
    store.workflow.set({ ...simple, stages: [...simple.stages!, other], links });
    changed.set(false);
    words.text = 'There was nothing to fix.';
    await show(entry('review'));
    expect(foot()).toEqual(['Open the conversation']);
    expect(label(host().querySelector('.sentence')!)).toContain('This branch has no change');
  });

  it('opens the review only when it has something to show', async () => {
    changed.set(true);
    await show(entry('review'));
    const openReview = vi.spyOn(TestBed.inject(PanelsStore), 'openReview').mockReturnValue();
    vi.spyOn(TestBed.inject(SelectionStore), 'selectBehind').mockReturnValue();
    read.mockResolvedValueOnce(false);
    button('Review the changes')!.click();
    await vi.waitFor(() =>
      expect(TestBed.inject(ToastStore).toasts()[0]?.message).toBe(
        'This branch has no change to review yet',
      ),
    );
    expect(openReview).not.toHaveBeenCalled();
    button('Review the changes')!.click();
    await vi.waitFor(() => expect(openReview).toHaveBeenCalledOnce());
  });

  it('asks nothing of a task that is done', async () => {
    words.text = 'Merged and cleaned up.';
    await show(entry('done'));
    expect(label(message()!)).toBe('Merged and cleaned up.');
    expect(foot()).toEqual(['Open the conversation']);
    expect(field()).toBeNull();
  });

  it('cuts a long stage name with its tooltip, beside a short status', async () => {
    await show(entry('build', Owner.$zero, HoldReason.HoldPaused));
    expect(label(host().querySelector('.status')!)).toBe('Paused');
    expect(host().querySelector('.back')!.getAttribute('title')).toBe('Implementation');
    expect(why()).toContain('once usage drops');
  });

  it('keeps the rest in its menu', async () => {
    store.workflows.set([simple, workflow(2, 'bugs')]);
    await show(entry('review'));
    const items = menu();
    expect(items.map((item) => item.label).filter(Boolean)).toEqual([
      'Rename',
      'Add a description',
      'History',
      'Copy the name of the branch',
      'Open the folder',
      'Copy the path',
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

  it('opens the folder of the worktree from its menu, and nothing without one', async () => {
    const shown = entry('build');
    await show(shown);
    const folder = menu().find((item) => item.label === 'Open the folder')!;
    expect(folder.items!.length).toBeGreaterThan(0);
    expect(host().textContent).not.toContain('shop.worktrees');
    fixture.componentInstance.entry.set({ ...shown, task: { ...shown.task, worktreePath: '' } });
    fixture.detectChanges();
    const labels = menu().map((item) => item.label);
    expect(labels).not.toContain('Open the folder');
    expect(labels).not.toContain('Copy the path');
  });
});

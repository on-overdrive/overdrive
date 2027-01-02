import { signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TaskStatus, type Task } from '@backend/domain';
import type { PullRequest } from '@backend/features/reviews';
import {
  CheckResult,
  HoldReason,
  Mover,
  Owner,
  type Hold,
  type TaskMove,
} from '@backend/features/workflows';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { FactoryMenus } from '../factory-menus';
import { FactoryStore } from '../factory-store';
import { factoryTask, withTests, type FactoryTask } from '../factory-task';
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

describe('TaskDetails', () => {
  const store = {
    workflow: signal(simple),
    workflows: signal([simple]),
    showStage: vi.fn(),
    assign: vi.fn(),
    resume: vi.fn(),
    moveTask: vi.fn(),
    changeWorkflow: vi.fn(),
    cancelChecks: vi.fn(),
  };
  const menus = { review: vi.fn(), open: vi.fn(), rareFor: () => [{ label: 'Take it yourself' }] };
  const returns = { stageOf: () => simple.stages![0], send: vi.fn(), sending: signal(false) };
  const pullRequest = signal<Partial<PullRequest> | undefined>(undefined);
  let moves: Partial<TaskMove>[];
  let fixture: ComponentFixture<TaskDetails>;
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

  beforeEach(() => {
    moves = [];
    pullRequest.set(undefined);
    store.workflows.set([simple]);
    vi.clearAllMocks();
    vi.stubGlobal('_wails', undefined);
    vi.spyOn(globalThis, 'fetch').mockImplementation(async () => Response.json(moves));
    TestBed.configureTestingModule({
      providers: [
        { provide: FactoryStore, useValue: store },
        { provide: FactoryMenus, useValue: menus },
        { provide: TestReturns, useValue: returns },
        { provide: TestListsStore, useValue: { listOf: () => undefined, read: vi.fn() } },
        {
          provide: ReviewsStore,
          useValue: { reviewOf: () => ({ pullRequest: pullRequest() }) },
        },
      ],
    });
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  const entry = (stageId: string, owner = Owner.$zero, hold?: HoldReason): FactoryTask =>
    factoryTask(
      {
        id: 'task',
        title: 'Fix login',
        status: TaskStatus.TaskStatusIdle,
        worktreePath: PATH,
      } as Task,
      [simple],
      { taskId: 'task', workflowId: 'simple', stageId, owner },
      '',
      false,
      false,
      hold ? ({ reason: hold, detail: 'it asks for a permission' } as Hold) : undefined,
    )!;

  async function show(shown: FactoryTask): Promise<void> {
    fixture = TestBed.createComponent(TaskDetails);
    fixture.componentRef.setInput('entry', shown);
    fixture.detectChanges();
    await vi.waitFor(() => expect(fetch).toHaveBeenCalled());
    await new Promise((resolve) => setTimeout(resolve));
    fixture.detectChanges();
  }

  it('tells why a task stalled, with the button that has it go on', async () => {
    await show(entry('build', Owner.$zero, HoldReason.HoldNotTold));
    const card = host().querySelector('app-task-state')!;
    expect(label(card)).toContain('did not get the instruction');
    expect(label(card)).toContain('it asks for a permission');
    expect(mains()).toEqual(['Resume']);
    button('Resume')!.click();
    expect(store.resume).toHaveBeenCalledOnce();
  });

  it('has no card and no main action when nothing is asked of the user', async () => {
    await show(entry('build'));
    expect(host().querySelector('app-task-state')).toBeNull();
    expect(mains()).toEqual([]);
    expect(host().querySelector('app-segmented-control')).toBeNull();
  });

  it('gives a task back to its agent where the user took it', async () => {
    await show(entry('build', Owner.OwnerHuman));
    expect(mains()).toEqual(['Review the changes']);
    button('Give it to the agent')!.click();
    expect(store.assign).toHaveBeenCalledExactlyOnceWith(expect.anything(), Owner.OwnerAgent);
  });

  it('shows the pull request to merge once, in the card', async () => {
    moves = [
      {
        id: 1,
        fromStageId: 'build',
        fromStage: 'Implementation',
        toStageId: 'build',
        movedBy: Mover.MoverAgent,
        checks: CheckResult.$zero,
        report: 'Added a cart',
      },
    ];
    pullRequest.set({ number: 7, state: 'open', url: 'https://forge/7' });
    await show(entry('build', Owner.OwnerHuman));
    expect(mains()).toEqual(['Open the pull request']);
    expect(host().querySelector('app-task-state .primary')).not.toBeNull();
    expect(label(host().querySelector('.report')!)).toContain('Added a cart');
  });

  it('sends the failing cases back from the foot of the panel', async () => {
    const tests = { text: '2/3', total: 3, checked: 2, failed: 1 };
    await show(withTests(entry('review'), tests));
    expect(mains()).toEqual(['Send the failing cases to Implementation']);
    host().querySelector<HTMLElement>('app-task-actions .primary')!.click();
    expect(returns.send).toHaveBeenCalledOnce();
  });

  it('moves a task whose cases pass, and still offers the way back', async () => {
    await show(withTests(entry('review'), { text: '3/3', total: 3, checked: 3, failed: 0 }));
    expect(mains()).toEqual(['Move to Done']);
    expect(label(button('Move to Implementation')!)).toBe('Move to Implementation changes');
    button('Move to Done')!.click();
    expect(store.moveTask).toHaveBeenCalledExactlyOnceWith(expect.anything(), 'done');
  });

  it('lists where a task can go, with the conditions and the cases left behind', async () => {
    store.workflows.set([simple, workflow(2, 'bugs')]);
    await show(withTests(entry('review'), { text: '1/3', total: 3, checked: 1, failed: 0 }));
    button('Move to')!.click();
    const items = TestBed.inject(ContextMenuStore).menu()!.items;
    expect(items.map(({ label: name, hint }) => [name, hint])).toEqual([
      ['Implementation', 'changes'],
      ['Done', 'Not checked: 2'],
      [undefined, undefined],
      [store.workflows()[1].name, 'Workflow'],
    ]);
    items.at(-1)!.run!();
    expect(store.changeWorkflow).toHaveBeenCalledOnce();
  });

  it('renames the task from its menu, beside what is rare', async () => {
    await show(entry('build'));
    host().querySelector<HTMLElement>('[aria-label="More actions"]')!.click();
    const items: MenuItem[] = TestBed.inject(ContextMenuStore).menu()!.items;
    expect(items.map((item) => item.label)).toEqual(['Rename', 'Take it yourself']);
    items[0].run!();
    fixture.detectChanges();
    expect(host().querySelector('app-task-title input')).not.toBeNull();
  });

  it('cuts the path of the worktree before its last folder, and keeps it whole at hand', async () => {
    await show(entry('build'));
    const path = host().querySelector('.path')!;
    expect(path.getAttribute('title')).toBe(PATH);
    expect(path.textContent.trim()).toBe(PATH);
    expect(path.querySelector('.folder')!.textContent).toBe('login');
  });
});

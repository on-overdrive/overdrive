import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { TaskStatus, type Task } from '@backend/domain';
import { InputSource, Owner, type Link } from '@backend/features/workflows';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { AGENT_CONVERSATIONS } from '../agent-conversations';
import { factoryTask, type FactoryTask } from '../factory-task';
import { FactoryStore } from '../factory-store';
import { ISSUE_TASKS } from '../issue-tasks';
import { workflowFrom, WORKFLOW_TEMPLATES } from '../workflow-templates';
import { WorkflowGraph } from './workflow-graph';

const workflow = { ...workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text), id: 'simple' };
const task = {
  id: 'task',
  title: 'Fix',
  worktreePath: '/fix',
  status: TaskStatus.TaskStatusRunning,
} as Task;
const placement = { taskId: 'task', workflowId: 'simple', stageId: 'build', owner: Owner.$zero };
const entry = factoryTask(task, [workflow], placement) as FactoryTask;

function pointer(type: string, x: number, y: number): MouseEvent {
  const event = new MouseEvent(type, { bubbles: true, clientX: x, clientY: y, button: 0 });
  return Object.assign(event, { pointerId: 1 });
}

describe('WorkflowGraph', () => {
  const store = {
    workflow: signal(workflow),
    inWorkflow: signal([entry]),
    stage: signal(undefined),
    selected: signal(undefined),
    editing: signal(false),
    showStage: vi.fn(),
    editStage: vi.fn(),
    insertStage: vi.fn(),
    arrange: vi.fn(),
    showTask: vi.fn(),
    moveStage: vi.fn(),
    moveTask: vi.fn(),
    edit: vi.fn(),
    workflows: signal([workflow, { ...workflow, id: 'other', name: 'Other' }]),
    assign: vi.fn(),
  };
  const openNewTask = vi.fn();
  const selectBehind = vi.fn();
  let host: HTMLElement;

  beforeEach(() => {
    vi.clearAllMocks();
    TestBed.configureTestingModule({
      providers: [
        { provide: AGENT_CONVERSATIONS, useValue: {} },
        { provide: ReviewsStore, useValue: { reviewOf: () => undefined } },
        {
          provide: SelectionStore,
          useValue: { select: vi.fn(), selectBehind, openDeletion: vi.fn(), openNewTask },
        },
        { provide: FactoryStore, useValue: store },
        { provide: ISSUE_TASKS, useValue: {} },
        {
          provide: ProjectsStore,
          useValue: { find: () => undefined, visible: signal([{ id: 'web', name: 'web' }]) },
        },
      ],
    });
    const fixture = TestBed.createComponent(WorkflowGraph);
    fixture.detectChanges();
    host = fixture.nativeElement as HTMLElement;
  });

  /** Presses, moves and releases as a pointer does, with the click that follows. */
  function drag(selector: string, from: [number, number], to: [number, number]): void {
    const element = host.querySelector<HTMLElement>(selector)!;
    element.dispatchEvent(pointer('pointerdown', ...from));
    element.dispatchEvent(pointer('pointermove', ...to));
    element.dispatchEvent(pointer('pointerup', ...to));
    element.click();
  }

  /** Right clicks an element and returns the entries of the menu that opens. */
  function menuOf(selector: string) {
    host
      .querySelector(selector)!
      .dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true }));
    return TestBed.inject(ContextMenuStore).menu()!.items;
  }

  /** The links of the workflow after the last edit. */
  const editedLinks = () =>
    store.edit.mock
      .lastCall![0](workflow)
      .links!.map((link: Link) => `${link.fromStageId}>${link.toStageId} ${link.condition}`.trim());

  it('links a stage to the one its handle is dragged to', () => {
    drag('.handle', [140, 40], [60, 420]);
    expect(editedLinks()).toContain('build>done');
    expect(store.moveStage).not.toHaveBeenCalled();
    expect(store.showStage).not.toHaveBeenCalled();
  });

  it('keeps the condition of a link pulled again, and links nothing outside a stage', () => {
    drag('.handle', [140, 40], [900, 900]);
    drag('.handle', [140, 40], [140, 60]);
    expect(store.edit).not.toHaveBeenCalled();
    drag('[class~=handle]', [140, 40], [60, 250]);
    expect(editedLinks()).toEqual(['build>review', 'review>build changes', 'review>done']);
  });

  it('removes a link from its menu, or its condition alone', () => {
    const items = () => menuOf('.link:nth-of-type(3)');
    items().find((item) => item.label === 'Remove the condition')!.run!();
    expect(editedLinks()).toEqual(['build>review', 'review>build', 'review>done']);
    items().find((item) => item.label === 'Remove the link')!.run!();
    expect(editedLinks()).toEqual(['build>review', 'review>done']);
  });

  it('offers to add a stage on the link under the pointer', () => {
    const shown = () => host.querySelectorAll<HTMLElement>('.insert.shown');
    const [link] = host.querySelectorAll('.link');
    expect(shown()).toHaveLength(0);
    link.dispatchEvent(new Event('pointerenter'));
    TestBed.tick();
    expect(shown()).toHaveLength(1);
    shown()[0].click();
    expect(store.insertStage).toHaveBeenCalledExactlyOnceWith(workflow.links![0]);
    link.dispatchEvent(new Event('pointerleave'));
    TestBed.tick();
    expect(shown()).toHaveLength(0);
    host.querySelector('.link.input')!.dispatchEvent(new Event('pointerenter'));
    TestBed.tick();
    shown()[0].click();
    expect(store.insertStage).toHaveBeenLastCalledWith(undefined);
  });

  it('shows every place to add a stage while the workflow is edited', () => {
    store.editing.set(true);
    TestBed.tick();
    expect(host.querySelectorAll('.insert.shown')).toHaveLength(workflow.links!.length + 1);
    store.editing.set(false);
  });

  it('moves the input, over the stage new tasks enter by until then', () => {
    drag('app-input-block', [50, -100], [150, -90]);
    expect(store.edit.mock.lastCall![0](workflow).input).toEqual({
      source: InputSource.InputManual,
      x: 130,
      y: -130,
    });
    expect(store.moveStage).not.toHaveBeenCalled();
  });

  it('moves a task from its menu', () => {
    const move = menuOf('.task').find((item) => item.label === 'Move to')!;
    expect(move.items!.map((item) => item.label)).toEqual(['Review', 'Done']);
    move.items![0].run!();
    expect(store.moveTask).toHaveBeenCalledWith(entry, 'review');
  });

  it('reviews the changes of a task from its menu', async () => {
    menuOf('.task').find((item) => item.label === 'Review the changes')!.run!();
    await vi.waitFor(() => expect(selectBehind).toHaveBeenCalledWith('task'));
    expect(TestBed.inject(PanelsStore).reviewOpen()).toBe(true);
  });

  it('opens the menu of a stage, and of the graph around it', () => {
    const labels = (selector: string) => menuOf(selector).map((item) => item.label);
    expect(labels('.header')).toContain('Edit the stage');
    expect(labels('.header')).not.toContain('Link to');
    expect(labels('.canvas')).toContain('Show the whole graph');
    menuOf('.header')[0].run!();
    expect(openNewTask).toHaveBeenCalledWith('web', undefined, {
      workflowId: 'simple',
      stageId: 'build',
    });
  });

  it('moves a stage where it is dropped, without choosing it', () => {
    drag('.header', [50, 60], [150, 90]);
    expect(store.moveStage).toHaveBeenCalledWith(workflow, 'build', { x: 130, y: 70 });
    expect(store.showStage).not.toHaveBeenCalled();
  });

  it('takes a stage from anywhere on it', () => {
    drag('.tasks', [150, 120], [250, 150]);
    expect(store.moveStage).toHaveBeenCalledWith(workflow, 'build', { x: 130, y: 70 });
    drag('.tasks', [150, 120], [150, 120]);
    expect(store.showStage).toHaveBeenCalledWith('build');
  });

  it('keeps a stage under the pointer when the graph scrolls during the move', () => {
    const header = host.querySelector('.header')!;
    header.dispatchEvent(pointer('pointerdown', 50, 60));
    header.dispatchEvent(pointer('pointermove', 60, 60));
    TestBed.tick();
    expect(host.classList).toContain('dragging');
    host.dispatchEvent(new WheelEvent('wheel', { deltaY: 40 }));
    header.dispatchEvent(pointer('pointermove', 60, 60));
    header.dispatchEvent(pointer('pointerup', 60, 60));
    TestBed.tick();
    expect(store.moveStage).toHaveBeenCalledWith(workflow, 'build', { x: 40, y: 80 });
    expect(host.classList).not.toContain('dragging');
  });

  it('puts a task in the stage it is dropped on', () => {
    drag('.task', [50, 110], [60, 250]);
    expect(store.moveTask).toHaveBeenCalledWith(entry, 'review');
    expect(store.showTask).not.toHaveBeenCalled();
  });

  it('leaves a task dropped outside the stages where it was', () => {
    drag('.task', [50, 110], [900, 900]);
    expect(store.moveTask).not.toHaveBeenCalled();
  });

  it('chooses on a click, even when the pointer trembles', () => {
    drag('.header', [50, 60], [52, 61]);
    expect(store.showStage).toHaveBeenCalledWith('build');
    drag('.task', [50, 110], [50, 112]);
    expect(store.showTask).toHaveBeenCalledWith(entry);
    expect(store.moveStage).not.toHaveBeenCalled();
  });

  const transform = () =>
    ['x', 'y', 'scale'].map((name) => parseFloat(host.style.getPropertyValue(`--graph-${name}`)));

  function press(label: string): void {
    host.querySelector<HTMLElement>(`button[aria-label="${label}"]`)!.click();
    TestBed.tick();
  }

  it('edits a stage on a double click, but not from one of its tasks', () => {
    const doubleClick = (selector: string) =>
      host.querySelector(selector)!.dispatchEvent(new MouseEvent('dblclick', { bubbles: true }));
    doubleClick('.task');
    expect(store.editStage).not.toHaveBeenCalled();
    doubleClick('.header');
    expect(store.editStage).toHaveBeenCalledExactlyOnceWith('build');
  });

  it('moves the graph by its background, then centers it again', () => {
    host.dispatchEvent(pointer('pointerdown', 500, 300));
    host.dispatchEvent(pointer('pointermove', 460, 380));
    host.dispatchEvent(pointer('pointerup', 460, 380));
    TestBed.tick();
    expect(transform()).toEqual([-40, 80, 1]);
    expect(store.moveStage).not.toHaveBeenCalled();
    press('Recenter');
    expect(transform()).toEqual([0, 0, 1]);
  });

  it('arranges the stages with the height each one has', () => {
    press('Auto layout');
    expect(store.arrange.mock.lastCall![0](workflow.stages![0])).toBe(98);
  });

  it('moves the graph with the wheel, and zooms around the pointer with a modifier', () => {
    host.dispatchEvent(new WheelEvent('wheel', { deltaX: 10, deltaY: 30 }));
    TestBed.tick();
    expect(transform()).toEqual([-10, -30, 1]);
    host.dispatchEvent(
      Object.assign(new MouseEvent('gesturechange', { clientX: 90, clientY: 70 }), { scale: 2 }),
    );
    TestBed.tick();
    expect(transform()).toEqual([-110, -130, 2]);
  });

  it('follows the pointer when a stage moves in a graph zoomed in', () => {
    press('Zoom in');
    drag('.header', [50, 60], [150, 110]);
    expect(store.moveStage).toHaveBeenCalledWith(workflow, 'build', { x: 110, y: 80 });
  });

  it('moves a stage with the arrow keys', () => {
    host
      .querySelector('.header')!
      .dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowDown', bubbles: true }));
    expect(store.moveStage).toHaveBeenCalledWith(workflow, 'build', { x: 30, y: 60 });
  });
});

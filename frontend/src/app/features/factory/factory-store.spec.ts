import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TaskKind, TaskStatus, type Task } from '@backend/domain';
import { Owner } from '@backend/features/workflows';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { BotsStore } from '@core/workspace/bots-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { FactoryStore } from './factory-store';
import { InstructionsStore } from './instructions-store';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

/** What the store asks of the backend, with the arguments of each call. */
const backend = vi.fn<(...values: unknown[]) => unknown>();

const task = (id: string, fields: Partial<Task> = {}) =>
  ({
    id,
    projectId: 'overdrive',
    kind: TaskKind.TaskKindWorktree,
    status: TaskStatus.TaskStatusIdle,
    ...fields,
  }) as Task;
const workflow = (index: number, id: string) => ({
  ...workflowFrom(WORKFLOW_TEMPLATES[index], (text) => text),
  id,
});

describe('FactoryStore', () => {
  const states: Record<string, string> = { opened: 'open' };
  const showFailure = vi.fn();
  const show = vi.fn();
  const offer = vi.fn();
  let store: FactoryStore;

  beforeEach(async () => {
    backend.mockReset().mockReturnValue(null);
    showFailure.mockReset();
    show.mockReset();
    offer.mockReset();
    localStorage.clear();
    // Nothing is read at start: the tests set the workflows themselves.
    vi.stubGlobal('_wails', undefined);
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) =>
      Response.json(backend(...JSON.parse(String(options?.body)).args.args)),
    );
    TestBed.configureTestingModule({
      providers: [
        {
          provide: TasksStore,
          useValue: {
            tasks: signal([
              task('new'),
              task('elsewhere'),
              task('opened'),
              task('asking', { projectId: 'verk', status: TaskStatus.TaskStatusWaitingForInput }),
              task('main', { kind: TaskKind.TaskKindMain }),
              task('bot'),
              task('hidden', { projectId: 'hidden' }),
            ]),
          },
        },
        {
          provide: ProjectsStore,
          useValue: { visible: signal([{ id: 'overdrive' }, { id: 'verk' }]) },
        },
        {
          provide: BotsStore,
          useValue: { botOfTask: (id: string) => (id === 'bot' ? { id } : undefined) },
        },
        {
          provide: ReviewsStore,
          useValue: { reviewOf: (id: string) => ({ pullRequest: { state: states[id] ?? '' } }) },
        },
        { provide: InstructionsStore, useValue: { offer } },
        { provide: ToastStore, useValue: { showFailure, show } },
      ],
    });
    TestBed.inject(PanelsStore).factoryEnabled.set(true);
    store = TestBed.inject(FactoryStore);
    store.workflows.set([workflow(0, 'simple'), workflow(2, 'bugs')]);
    for (const id of ['new', 'opened', 'hidden', 'bot', 'main']) {
      await store.addTask(task(id), store.workflows()[0]);
    }
    await store.addTask(task('asking', { projectId: 'verk' }), store.workflows()[0]);
    store.showWorkflow('simple');
    for (const mock of [backend, show, offer]) {
      mock.mockClear();
    }
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  const places = () =>
    Object.fromEntries(store.inWorkflow().map((entry) => [entry.task.id, entry.stage.id]));
  const entry = (id: string) => store.tasks().find((candidate) => candidate.task.id === id)!;

  it('leaves the choice of a new workflow for one of the tabs', () => {
    store.workflows.set([workflow(0, 'simple')]);
    store.choosing.set(true);
    store.showWorkflow('simple');
    expect(store.choosing()).toBe(false);
  });

  it('shows the tasks put in the factory, in the projects of the sidebar', () => {
    expect(places()).toEqual({ new: 'build', opened: 'review', asking: 'build' });
  });

  it('keeps a moved task in its stage, and gives it to the owner of the stage', async () => {
    await store.assign(entry('new'), Owner.OwnerHuman);
    expect(entry('new').owner).toBe(Owner.OwnerHuman);
    await store.moveTask(entry('new'), 'done');
    expect(backend).toHaveBeenLastCalledWith({
      taskId: 'new',
      workflowId: 'simple',
      stageId: 'done',
      owner: Owner.$zero,
    });
    expect(places()['new']).toBe('done');
    expect(store.selected()?.owner).toBe(Owner.OwnerAgent);
  });

  it('holds no task while the factory is off', () => {
    expect(store.entryOf('new')).toBeDefined();
    TestBed.inject(PanelsStore).factoryEnabled.set(false);
    expect(store.entryOf('new')).toBeUndefined();
  });

  it('offers the instruction of the stage a task moves to, not when it only changes hands', async () => {
    await store.assign(entry('new'), Owner.OwnerHuman);
    expect(offer).not.toHaveBeenCalled();
    await store.moveTask(entry('opened'), 'build');
    expect(offer).toHaveBeenCalledWith(
      expect.objectContaining({ id: 'opened' }),
      store.workflow()!.stages![0],
      store.workflow(),
    );
  });

  it('follows a task to another workflow', async () => {
    await store.changeWorkflow(entry('opened'), store.workflows()[1]);
    expect(store.workflow()?.id).toBe('bugs');
    expect(places()).toEqual({ opened: 'check' });
    expect(store.selected()?.task.id).toBe('opened');
  });

  it('goes round the tasks waiting for the user, across the workflows', () => {
    store.showWorkflow('bugs');
    const seen = [1, 2, 3].map(() => {
      store.showNextWaiting();
      return store.selected()?.task.id;
    });
    expect(store.workflow()?.id).toBe('simple');
    expect(seen).toEqual(['opened', 'asking', 'opened']);
  });

  it('takes the tasks of a closed workflow away with it', async () => {
    await store.changeWorkflow(entry('new'), store.workflows()[1]);
    await store.close('bugs');
    expect(entry('new')).toBeUndefined();
    expect(places()).toEqual({ opened: 'review', asking: 'build' });
  });

  it('adds a task made elsewhere, where its pull request leads, and offers it the instruction', async () => {
    const elsewhere = task('elsewhere', { title: 'Fix' });
    await store.addTask(elsewhere, store.workflows()[1]);
    expect(entry('elsewhere')).toMatchObject({ workflowId: 'bugs', stage: { id: 'fix' } });
    expect(offer).toHaveBeenCalledWith(
      elsewhere,
      expect.objectContaining({ id: 'fix' }),
      store.workflows()[1],
    );
  });

  it('takes a task out of the factory', async () => {
    await store.removeTask(entry('new'));
    expect(backend).toHaveBeenLastCalledWith('new');
    expect(showFailure).not.toHaveBeenCalled();
  });

  it('puts a closed workflow back after the others, and shows it', async () => {
    const [, bugs] = store.workflows();
    await store.close('bugs');
    store.choosing.set(true);
    backend.mockReturnValue(bugs);
    await store.reopen('bugs');
    expect(store.workflows().map(({ id }) => id)).toEqual(['simple', 'bugs']);
    expect([store.workflow()?.id, store.choosing()]).toEqual(['bugs', false]);
  });

  it('opens a custom workflow for editing, and adds stages after the chosen one', async () => {
    backend.mockImplementation((workflow) => ({ ...(workflow as object), id: 'mine' }));
    await store.create(WORKFLOW_TEMPLATES.find((template) => template.custom)!);
    expect([store.workflow()?.id, store.editing()]).toEqual(['mine', true]);
    await store.addStage();
    const [first, added] = store.workflow()!.stages!;
    expect(store.stage()).toEqual(added);
    expect(store.workflow()!.links).toEqual([
      { fromStageId: first.id, toStageId: added.id, condition: '' },
    ]);
  });

  it('arranges a replaced workflow only when its graph is another', async () => {
    const before = store.workflow()!;
    const placed = before.stages!.map((stage) => ({ ...stage, x: stage.x + 7 }));
    await store.replace({ ...before, name: 'Renamed', stages: placed });
    expect(store.workflow()!.stages).toEqual(placed);
    const added = { ...placed[0], id: 'tests', name: 'Tests', x: placed[0].x, y: placed[0].y };
    await store.replace({ ...store.workflow()!, stages: [...placed, added] });
    const places = store.workflow()!.stages!.map(({ x, y }) => `${x} ${y}`);
    expect(new Set(places).size).toBe(placed.length + 1);
  });

  it('arranges the stages, and puts them back without losing what changed since', async () => {
    await store.moveStage(store.workflow()!, 'done', { x: 700, y: 10 });
    await store.arrange(() => 98);
    const done = () => store.workflow()!.stages!.find((stage) => stage.id === 'done');
    expect(done()).not.toMatchObject({ x: 700, y: 10 });
    await store.rename(store.workflow()!, 'Renamed');
    show.mock.lastCall![2].run();
    expect(done()).toMatchObject({ x: 700, y: 10 });
    expect(store.workflow()!.name).toBe('Renamed');
  });

  it('edits the stage added on a link', async () => {
    await store.insertStage(store.workflow()!.links![0]);
    expect(store.editing()).toBe(true);
    expect(store.stage()).toEqual(store.workflow()!.stages!.at(-1));
    await store.cancelEditing();
    expect(store.workflow()!.stages).toHaveLength(3);
  });

  it('puts the workflow back as it was when the edition is cancelled, and undoes it', async () => {
    const before = store.workflow()!;
    store.editStage('review');
    await store.addStage();
    await store.moveStage(store.workflow()!, 'build', { x: 500, y: 0 });
    const edited = store.workflow();
    await store.cancelEditing();
    expect(store.editing()).toBe(false);
    expect(store.workflow()).toEqual(before);
    expect(backend).toHaveBeenLastCalledWith(before);
    show.mock.lastCall![2].run();
    expect(store.workflow()).toEqual(edited);
  });

  it('keeps the changes once finished, and saves nothing when nothing changed', async () => {
    store.startEditing();
    await store.addStage();
    store.finishEditing();
    await store.cancelEditing();
    expect(store.workflow()!.stages).toHaveLength(4);
    backend.mockClear();
    store.startEditing();
    store.workflows.update((workflows) => structuredClone(workflows));
    await store.cancelEditing();
    expect(backend).not.toHaveBeenCalled();
    expect(show).not.toHaveBeenCalled();
  });

  it('edits one workflow at a time', () => {
    store.startEditing();
    store.showWorkflow('bugs');
    expect(store.editing()).toBe(false);
    store.showWorkflow('simple');
    expect(store.editing()).toBe(true);
  });

  it('tells when a change is not saved', async () => {
    backend.mockImplementation(() => {
      throw new Error('disk full');
    });
    await store.moveTask(entry('new'), 'review');
    expect(showFailure).toHaveBeenCalled();
    expect(offer).not.toHaveBeenCalled();
  });
});

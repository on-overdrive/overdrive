import { describe, expect, it } from 'vitest';
import { TaskStatus, type Task } from '@backend/domain';
import {
  HoldReason,
  Owner,
  type Hold,
  type Placement,
  type Workflow,
} from '@backend/features/workflows';
import { factoryTask, withTests } from './factory-task';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

const workflow = (index: number, id: string): Workflow => ({
  ...workflowFrom(WORKFLOW_TEMPLATES[index], (text) => text),
  id,
});
const simple = workflow(0, 'simple');
const bugs = workflow(2, 'bugs');
const task = (status = TaskStatus.TaskStatusIdle) => ({ id: 'task', status }) as Task;
const placed = (fields: Partial<Placement>): Placement => ({
  taskId: 'task',
  workflowId: 'simple',
  stageId: 'review',
  owner: Owner.$zero,
  ...fields,
});

describe('factoryTask', () => {
  const cases = [
    { state: undefined, stage: 'build' },
    { state: 'draft', stage: 'build' },
    { state: 'closed', stage: 'build' },
    { state: 'open', stage: 'review' },
    { state: 'merged', stage: 'done' },
  ];
  for (const { state, stage } of cases) {
    it(`puts a task whose stage is gone, with ${state ?? 'no'} pull request, in ${stage}`, () => {
      const entry = factoryTask(task(), [simple, bugs], placed({ stageId: 'gone' }), state);
      expect(entry?.workflowId).toBe('simple');
      expect(entry?.stage.id).toBe(stage);
    });
  }

  it('keeps a task where the user put it, whatever its pull request', () => {
    const placement = placed({ workflowId: 'bugs', stageId: 'reproduce' });
    const entry = factoryTask(task(), [simple, bugs], placement, 'merged');
    expect([entry?.workflowId, entry?.stage.id]).toEqual(['bugs', 'reproduce']);
  });

  it('leaves out a task nobody put in the factory, or whose workflow is closed', () => {
    expect(factoryTask(task(), [simple], undefined)).toBeUndefined();
    expect(factoryTask(task(), [simple], placed({ workflowId: 'closed' }))).toBeUndefined();
  });

  it('calls the user for their tasks at rest, not while an agent works', () => {
    expect(factoryTask(task(), [simple], placed({}))).toMatchObject({
      owner: Owner.OwnerHuman,
      needsUser: true,
      look: { label: 'Your turn' },
    });
    const working = factoryTask(task(TaskStatus.TaskStatusRunning), [simple], placed({}));
    expect(working).toMatchObject({ needsUser: false, look: { label: 'Working', working: true } });
  });

  it('calls the user for a stalled task, not for one that goes on by itself', () => {
    const held = (reason: HoldReason, status?: TaskStatus, fields: Partial<Placement> = {}) =>
      factoryTask(
        task(status),
        [simple],
        placed({ stageId: 'build', ...fields }),
        '',
        false,
        false,
        { taskId: 'task', reason, detail: '', since: '' } satisfies Hold,
      );
    expect(held(HoldReason.HoldTurnEnded)).toMatchObject({
      needsUser: true,
      look: { label: 'Stalled' },
      hold: { reason: HoldReason.HoldTurnEnded },
    });
    expect(held(HoldReason.HoldStopped, TaskStatus.TaskStatusFailed)?.look.label).toBe('Stalled');
    expect(held(HoldReason.HoldPaused)).toMatchObject({
      needsUser: false,
      look: { label: 'Paused until usage drops' },
    });
    expect(held(HoldReason.HoldStopped, TaskStatus.TaskStatusRunning)).toMatchObject({
      needsUser: false,
      look: { label: 'Working' },
      hold: undefined,
    });
    expect(held(HoldReason.HoldStopped, undefined, { stageId: 'review' })?.look.label).toBe(
      'Your turn',
    );
  });

  it('tells that the checks run once the agent rests', () => {
    const checked = (status: TaskStatus) =>
      factoryTask(task(status), [simple], placed({ stageId: 'build' }), '', false, true);
    expect(checked(TaskStatus.TaskStatusCompleted)).toMatchObject({
      checking: true,
      needsUser: false,
      look: { label: 'Checking' },
    });
    expect(checked(TaskStatus.TaskStatusRunning)?.look.label).toBe('Working');
  });

  it('lets the user take a task from a stage of agents', () => {
    const placement = placed({ stageId: 'build', owner: Owner.OwnerHuman });
    expect(factoryTask(task(), [simple], placement)?.needsUser).toBe(true);
    const question = task(TaskStatus.TaskStatusWaitingForInput);
    expect(factoryTask(question, [simple], placed({ stageId: 'build' }))?.needsUser).toBe(true);
  });

  it('asks nothing for the work that is done', () => {
    const placement = placed({ stageId: 'done', owner: Owner.OwnerHuman });
    expect(factoryTask(task(), [simple], placement)).toMatchObject({
      needsUser: false,
      look: { label: 'Done' },
    });
  });
});

describe('an agent that asks something', () => {
  it('needs the user, though its status tells nothing', () => {
    const entry = factoryTask(task(), [simple], placed({ stageId: 'build' }), '', true);
    expect([entry?.look.label, entry?.needsUser]).toEqual(['Needs you', true]);
  });
});

describe('the templates', () => {
  it('link stages that exist, and take new and merged tasks', () => {
    for (const [index, template] of WORKFLOW_TEMPLATES.entries()) {
      const made = workflow(index, template.name);
      const identifiers = new Set(made.stages?.map((stage) => stage.id));
      expect(identifiers.size).toBe(template.stages.length);
      for (const link of made.links ?? []) {
        expect(identifiers.has(link.fromStageId) && identifiers.has(link.toStageId)).toBe(true);
      }
      const lost = placed({ workflowId: template.name, stageId: 'gone' });
      // A custom workflow starts with no end: the user adds it.
      expect(factoryTask(task(), [made], lost, 'merged')?.stage.final).toBe(!template.custom);
      expect(factoryTask(task(), [made], lost)?.stage.entry).toBe('created');
    }
  });
});

describe('withTests', () => {
  const tests = (checked: number, failed = 0) => ({ text: '', checked, total: 3, failed });
  const shown = (stageId: string, badge?: ReturnType<typeof tests>) =>
    withTests(factoryTask(task(), [simple], placed({ stageId }))!, badge).tests;

  it('shows the tests of a task of the user, and at the end those not passed', () => {
    expect(shown('review', tests(3))).toBeDefined();
    expect(shown('build', tests(1))).toBeUndefined();
    expect(shown('done', tests(3))).toBeUndefined();
    expect(shown('done', tests(2))).toBeDefined();
    expect(shown('done', tests(3, 1))).toBeDefined();
    expect(shown('review')).toBeUndefined();
  });
});

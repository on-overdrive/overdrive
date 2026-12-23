import { describe, expect, it } from 'vitest';
import { TaskStatus, type Task } from '@backend/domain';
import { Owner, type Placement, type Workflow } from '@backend/features/workflows';
import { factoryTask } from './factory-task';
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
    it(`puts a task with ${state ?? 'no'} pull request in ${stage}`, () => {
      const entry = factoryTask(task(), [simple, bugs], undefined, state);
      expect(entry?.workflowId).toBe('simple');
      expect(entry?.stage.id).toBe(stage);
    });
  }

  it('keeps a task where the user put it, whatever its pull request', () => {
    const placement = placed({ workflowId: 'bugs', stageId: 'reproduce' });
    const entry = factoryTask(task(), [simple, bugs], placement, 'merged');
    expect([entry?.workflowId, entry?.stage.id]).toEqual(['bugs', 'reproduce']);
  });

  it('falls back when the workflow or the stage of a task is gone', () => {
    const lostWorkflow = placed({ workflowId: 'gone', owner: Owner.OwnerHuman });
    const entry = factoryTask(task(), [simple], lostWorkflow);
    expect([entry?.stage.id, entry?.owner]).toEqual(['build', Owner.OwnerAgent]);
    const lostStage = placed({ workflowId: 'bugs', stageId: 'gone' });
    expect(factoryTask(task(), [simple, bugs], lostStage)?.stage.id).toBe('fix');
    expect(factoryTask(task(), [], undefined)).toBeUndefined();
  });

  it('calls the user for their tasks at rest, not while an agent works', () => {
    expect(factoryTask(task(), [simple], placed({}))).toMatchObject({
      owner: Owner.OwnerHuman,
      needsUser: true,
      look: { label: 'Your turn' },
    });
    const working = factoryTask(task(TaskStatus.TaskStatusRunning), [simple], placed({}));
    expect(working).toMatchObject({ needsUser: false, look: { label: 'Working' } });
  });

  it('lets the user take a task from a stage of agents', () => {
    const placement = placed({ stageId: 'build', owner: Owner.OwnerHuman });
    expect(factoryTask(task(), [simple], placement)?.needsUser).toBe(true);
    const question = task(TaskStatus.TaskStatusWaitingForInput);
    expect(factoryTask(question, [simple], undefined)?.needsUser).toBe(true);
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
    const entry = factoryTask(task(), [workflow(0, 'simple')], undefined, '', true);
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
      // A custom workflow starts with no end: the user adds it.
      expect(factoryTask(task(), [made], undefined, 'merged')?.stage.final).toBe(!template.custom);
      expect(factoryTask(task(), [made], undefined)?.stage.entry).toBe('created');
    }
  });
});

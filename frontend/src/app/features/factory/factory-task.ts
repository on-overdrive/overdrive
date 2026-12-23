import { TaskStatus, type Task } from '@backend/domain';
import {
  Entry,
  Owner,
  type AgentChoice,
  type Placement,
  type Stage,
  type Workflow,
} from '@backend/features/workflows';
import type { IconName } from '@shared/icon/icon';

/** How a task shows: an icon, a colour of the theme and words. */
export interface TaskLook {
  icon: IconName;
  color: string;
  label: string;
}

/** A task in a stage of a workflow. */
export interface FactoryTask {
  task: Task;
  workflowId: string;
  stage: Stage;
  owner: Owner;
  look: TaskLook;
  /** Whether it waits for the user. */
  needsUser: boolean;
}

const LOOKS: Record<TaskStatus, TaskLook> = {
  [TaskStatus.$zero]: { icon: 'pause', color: 'var(--color-status-idle)', label: 'Idle' },
  [TaskStatus.TaskStatusCreating]: {
    icon: 'pending',
    color: 'var(--color-status-running)',
    label: 'Preparing',
  },
  [TaskStatus.TaskStatusIdle]: {
    icon: 'pause',
    color: 'var(--color-status-idle)',
    label: 'Idle',
  },
  [TaskStatus.TaskStatusRunning]: {
    icon: 'play',
    color: 'var(--color-status-running)',
    label: 'Working',
  },
  [TaskStatus.TaskStatusWaitingForInput]: {
    icon: 'question',
    color: 'var(--color-status-waiting)',
    label: 'Needs you',
  },
  [TaskStatus.TaskStatusCompleted]: {
    icon: 'check',
    color: 'var(--color-status-completed)',
    label: 'Turn finished',
  },
  [TaskStatus.TaskStatusFailed]: {
    icon: 'close',
    color: 'var(--color-status-failed)',
    label: 'Failed',
  },
};
const YOUR_TURN: TaskLook = {
  icon: 'user',
  color: 'var(--color-status-waiting)',
  label: 'Your turn',
};
const DONE: TaskLook = { icon: 'check', color: 'var(--color-status-completed)', label: 'Done' };

/** Statuses of an agent at rest: what shows is then who the task is for. */
const RESTING: ReadonlySet<TaskStatus> = new Set([
  TaskStatus.$zero,
  TaskStatus.TaskStatusIdle,
  TaskStatus.TaskStatusCompleted,
]);

/** The agent a stage chose; undefined for a stage of the user, the end, or the agent of the task. */
export function stageAgent(stage: Stage | undefined): AgentChoice | undefined {
  const own = stage?.owner === Owner.OwnerAgent && !stage.final ? stage.agent : undefined;
  return own?.providerIdentifier ? own : undefined;
}

/** The stage that takes a task the user did not place, from its pull request. */
export function entryStage(workflow: Workflow, pullRequestState = ''): Stage | undefined {
  const stages = workflow.stages ?? [];
  const entering = (entry: Entry) => stages.find((stage) => stage.entry === entry);
  const fromPullRequest =
    pullRequestState === 'merged'
      ? entering(Entry.EntryPullRequestMerged)
      : pullRequestState === 'open'
        ? entering(Entry.EntryPullRequestOpened)
        : undefined;
  return fromPullRequest ?? entering(Entry.EntryCreated) ?? stages[0];
}

/**
 * Finds the stage of a task: where the user put it, else where its pull
 * request leads in the first workflow. An agent at work shows as such even
 * in a stage for the user.
 */
export function factoryTask(
  task: Task,
  workflows: readonly Workflow[],
  placement: Placement | undefined,
  pullRequestState = '',
  asking = false,
): FactoryTask | undefined {
  const placed = workflows.find((workflow) => workflow.id === placement?.workflowId);
  const workflow = placed ?? workflows[0];
  if (!workflow) {
    return undefined;
  }
  const stage =
    (placed && placed.stages?.find((candidate) => candidate.id === placement?.stageId)) ??
    entryStage(workflow, pullRequestState);
  if (!stage) {
    return undefined;
  }
  const owner = (placed && placement?.owner) || stage.owner;
  const resting = RESTING.has(task.status);
  let look = LOOKS[task.status] ?? LOOKS[TaskStatus.$zero];
  if (asking) {
    look = LOOKS[TaskStatus.TaskStatusWaitingForInput];
  } else if (resting && stage.final) {
    look = DONE;
  } else if (resting && owner === Owner.OwnerHuman) {
    look = YOUR_TURN;
  }
  return {
    task,
    workflowId: workflow.id,
    stage,
    owner,
    look,
    needsUser: look === YOUR_TURN || look === LOOKS[TaskStatus.TaskStatusWaitingForInput],
  };
}

/** A stage that may follow another, and the condition to go there. */
export interface NextStage {
  stage: Stage;
  condition: string;
}

/** The stages the links of a workflow lead to from one of its stages. */
export function nextStages(workflow: Workflow | undefined, stageId: string): NextStage[] {
  return (workflow?.links ?? [])
    .filter((link) => link.fromStageId === stageId)
    .flatMap((link) => {
      const stage = workflow?.stages?.find((candidate) => candidate.id === link.toStageId);
      return stage ? [{ stage, condition: link.condition }] : [];
    });
}

/** Whether a stage leads to another one. */
function leadsTo(workflow: Workflow | undefined, fromId: string, toId: string): boolean {
  return nextStages(workflow, fromId).some(({ stage }) => stage.id === toId);
}

/**
 * The stages an approval may lead to: those the task does not come back from,
 * and among them the one without a condition when there is one.
 */
export function approvedStages(workflow: Workflow | undefined, stageId: string): NextStage[] {
  const next = nextStages(workflow, stageId);
  const onward = next.filter(({ stage }) => !leadsTo(workflow, stage.id, stageId));
  const candidates = onward.length > 0 ? onward : next;
  const unconditional = candidates.filter((candidate) => !candidate.condition);
  return unconditional.length > 0 ? unconditional : candidates;
}

/** The way back of a task whose user asks for changes. */
export interface ChangesReturn {
  /** The stage where its agent makes them. */
  stage: Stage;
  /** The stage it goes to once they are made. */
  next: Stage;
}

/**
 * Finds the stage of an agent that a task goes back to for changes, before it
 * returns to this one; from the end, as from the stage before.
 */
export function changesReturn(
  workflow: Workflow | undefined,
  stageId: string,
): ChangesReturn | undefined {
  const stage = workflow?.stages?.find(({ id }) => id === stageId);
  if (!stage) {
    return undefined;
  }
  if (!stage.final) {
    const back = nextStages(workflow, stageId).find(
      (next) =>
        next.stage.owner === Owner.OwnerAgent &&
        !next.stage.final &&
        leadsTo(workflow, next.stage.id, stageId),
    );
    return back && { stage: back.stage, next: stage };
  }
  const before = (workflow?.stages ?? []).filter(
    (candidate) => !candidate.final && leadsTo(workflow, candidate.id, stageId),
  );
  for (const candidate of before) {
    const back =
      candidate.owner === Owner.OwnerAgent
        ? { stage: candidate, next: stage }
        : changesReturn(workflow, candidate.id);
    if (back) {
      return back;
    }
  }
  return undefined;
}

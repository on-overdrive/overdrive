import { TaskStatus, type Task } from '@backend/domain';
import {
  Entry,
  HoldReason,
  Owner,
  type AgentChoice,
  type Hold,
  type Placement,
  type Stage,
  type Workflow,
} from '@backend/features/workflows';
import type { IconName } from '@shared/icon/icon';
import type { TestBadge } from './test-badge';

/** How a task shows: an icon, a colour of the theme and words. */
export interface TaskLook {
  icon: IconName;
  color: string;
  label: string;
  /** A shorter label, where the rest is told beside it. */
  short?: string;
  /** Whether its agent works now. */
  working?: boolean;
  /** Whether its agent failed. */
  failed?: boolean;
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
  /** Whether the checks of its project run, to let it move on. */
  checking: boolean;
  /** Why it does not move on, when its agent should have. */
  hold?: Hold;
  /** How far the user is with its cases, while that is theirs to look at. */
  tests?: TestBadge;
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
    working: true,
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
    failed: true,
  },
};
const YOUR_TURN: TaskLook = {
  icon: 'user',
  color: 'var(--color-status-waiting)',
  label: 'Your turn',
};
const CHECKING: TaskLook = {
  icon: 'test',
  color: 'var(--color-status-running)',
  label: 'Checking',
};
const STALLED: TaskLook = {
  icon: 'warning',
  color: 'var(--color-status-failed)',
  label: 'Stalled',
};
const PAUSED: TaskLook = {
  icon: 'pause',
  color: 'var(--color-status-idle)',
  label: 'Paused until usage drops',
  short: 'Paused',
};
const DONE: TaskLook = { icon: 'check', color: 'var(--color-status-completed)', label: 'Done' };

/** Statuses of an agent at rest: what shows is then who the task is for. */
const RESTING: ReadonlySet<TaskStatus> = new Set([
  TaskStatus.$zero,
  TaskStatus.TaskStatusIdle,
  TaskStatus.TaskStatusCompleted,
]);

/** Whether an agent asks the user something. */
export function waitsForAnswer({ look }: FactoryTask): boolean {
  return look === LOOKS[TaskStatus.TaskStatusWaitingForInput];
}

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
 * Finds the stage of a task of the factory; undefined for a task that is not in
 * it, or whose workflow is closed. When its stage is gone, it is where its pull
 * request leads. An agent at work shows as such even in a stage for the user.
 */
export function factoryTask(
  task: Task,
  workflows: readonly Workflow[],
  placement: Placement | undefined,
  pullRequestState = '',
  asking = false,
  checking = false,
  hold?: Hold,
): FactoryTask | undefined {
  const workflow = workflows.find(({ id }) => id === placement?.workflowId);
  const stage =
    workflow?.stages?.find((candidate) => candidate.id === placement?.stageId) ??
    (workflow && entryStage(workflow, pullRequestState));
  if (!workflow || !stage) {
    return undefined;
  }
  const owner = placement?.owner || stage.owner;
  const resting = RESTING.has(task.status);
  const stopped = resting || task.status === TaskStatus.TaskStatusFailed;
  const held = stopped && owner === Owner.OwnerAgent && !stage.final ? hold : undefined;
  let look = LOOKS[task.status] ?? LOOKS[TaskStatus.$zero];
  if (asking) {
    look = LOOKS[TaskStatus.TaskStatusWaitingForInput];
  } else if (resting && checking) {
    look = CHECKING;
  } else if (resting && stage.final) {
    look = DONE;
  } else if (resting && owner === Owner.OwnerHuman) {
    look = YOUR_TURN;
  } else if (held) {
    look = held.reason === HoldReason.HoldPaused ? PAUSED : STALLED;
  }
  return {
    task,
    workflowId: workflow.id,
    stage,
    owner,
    look,
    needsUser:
      look === YOUR_TURN ||
      look === STALLED ||
      look === LOOKS[TaskStatus.TaskStatusWaitingForInput],
    checking,
    hold: held,
  };
}

/**
 * Adds how far the tests are to a task of the user, or to one that ended
 * without all its cases passing.
 */
export function withTests(entry: FactoryTask, tests: TestBadge | undefined): FactoryTask {
  const { owner, stage } = entry;
  const unfinished = tests !== undefined && tests.checked - tests.failed < tests.total;
  const shown = stage.final ? unfinished : owner === Owner.OwnerHuman;
  return shown && tests ? { ...entry, tests } : entry;
}

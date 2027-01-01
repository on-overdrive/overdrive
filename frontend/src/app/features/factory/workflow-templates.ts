import {
  Entry,
  Owner,
  type AgentChoice,
  type Stage,
  type Workflow,
} from '@backend/features/workflows';
import type { IconName } from '@shared/icon/icon';

/** Space from one column or row of a template to the next, in pixels. */
export const COLUMN_STEP = 310;
export const ROW_STEP = 180;
/** Where the first stage of a template sits, in pixels. */
const FIRST_COLUMN_X = 30;
const FIRST_ROW_Y = 40;

/** A stage of a template; its place is a column and a row, from 0. */
interface TemplateStage {
  identifier: string;
  name: string;
  icon: IconName;
  owner: Owner;
  entry: Entry;
  final?: boolean;
  /** What its agent is told when a task arrives. */
  instruction?: string;
  /** Holds its tasks until the checks of their project pass. */
  checks?: boolean;
  /** Merges the latest base into the branch before the checks. */
  latestBase?: boolean;
  /** Starts a new conversation, to judge the work afresh. */
  freshSession?: boolean;
  /** How many rounds its agent gets before the user takes over. */
  maximumRounds?: number;
  /** Has an agent write the cases the user tests there. */
  testCases?: boolean;
  column: number;
  row: number;
}

/** A workflow offered as a start. */
export interface WorkflowTemplate {
  name: string;
  description: string;
  icon: IconName;
  stages: TemplateStage[];
  /** From a stage, to a stage, and the condition to go there. */
  links: [from: string, to: string, condition: string][];
  /** Whether it is only a start, for the user to edit at once. */
  custom?: boolean;
}

const BUILD_INSTRUCTION =
  'Do what was asked, or the changes the review asks for. Run the tests, then push and open the pull request if there is none.';

/** What keeps the stages that write code from going on alone with work that fails. */
const GUARDED = { checks: true, latestBase: true, maximumRounds: 3 } as const;

const DONE = {
  identifier: 'done',
  name: 'Done',
  icon: 'flag',
  owner: Owner.OwnerAgent,
  entry: Entry.EntryPullRequestMerged,
  final: true,
} as const;

export const WORKFLOW_TEMPLATES: readonly WorkflowTemplate[] = [
  {
    name: 'Simple',
    description: 'An agent writes the code, you review it',
    icon: 'code',
    stages: [
      {
        identifier: 'build',
        name: 'Implementation',
        icon: 'code',
        owner: Owner.OwnerAgent,
        instruction: BUILD_INSTRUCTION,
        ...GUARDED,
        entry: Entry.EntryCreated,
        column: 0,
        row: 0,
      },
      {
        identifier: 'review',
        name: 'Review',
        icon: 'show',
        owner: Owner.OwnerHuman,
        testCases: true,
        entry: Entry.EntryPullRequestOpened,
        column: 0,
        row: 1,
      },
      { ...DONE, column: 0, row: 2 },
    ],
    links: [
      ['build', 'review', ''],
      ['review', 'build', 'changes'],
      ['review', 'done', ''],
    ],
  },
  {
    name: 'Plan first',
    description: 'You approve the plan before the code',
    icon: 'plan',
    stages: [
      {
        identifier: 'plan',
        name: 'Plan',
        icon: 'plan',
        owner: Owner.OwnerAgent,
        instruction: 'Write the plan of this task and stop there: change no file.',
        entry: Entry.EntryManual,
        column: 0,
        row: 0,
      },
      {
        identifier: 'approval',
        name: 'Plan approval',
        icon: 'approval',
        owner: Owner.OwnerHuman,
        entry: Entry.EntryManual,
        column: 1,
        row: 0,
      },
      {
        identifier: 'build',
        name: 'Implementation',
        icon: 'code',
        owner: Owner.OwnerAgent,
        instruction: BUILD_INSTRUCTION,
        ...GUARDED,
        // Nothing tells that a task only plans: it starts here until moved.
        entry: Entry.EntryCreated,
        column: 1,
        row: 1,
      },
      {
        identifier: 'review',
        name: 'Review',
        icon: 'show',
        owner: Owner.OwnerAgent,
        instruction:
          'Review the changes of this branch: look for bugs and missing tests, and report what you find without changing anything.',
        freshSession: true,
        entry: Entry.EntryPullRequestOpened,
        column: 2,
        row: 1,
      },
      {
        // The pull request brings tasks to the review of the agent, which comes first.
        identifier: 'user-review',
        name: 'Your review',
        icon: 'approval',
        owner: Owner.OwnerHuman,
        testCases: true,
        entry: Entry.EntryManual,
        column: 2,
        row: 2,
      },
      { ...DONE, column: 3, row: 2 },
    ],
    links: [
      ['plan', 'approval', ''],
      ['approval', 'plan', 'to rework'],
      ['approval', 'build', 'approved'],
      ['build', 'review', ''],
      ['review', 'build', 'changes'],
      ['review', 'user-review', ''],
      ['user-review', 'build', 'changes'],
      ['user-review', 'done', ''],
    ],
  },
  {
    name: 'Bug fix',
    description: 'The agent reproduces and fixes it, you check',
    icon: 'bug',
    stages: [
      {
        identifier: 'reproduce',
        name: 'Reproduce',
        icon: 'bug',
        owner: Owner.OwnerAgent,
        instruction:
          'Reproduce the bug with a test that fails and explain its cause. Do not fix it yet.',
        entry: Entry.EntryManual,
        column: 0,
        row: 0,
      },
      {
        identifier: 'fix',
        name: 'Fix',
        icon: 'wrench',
        owner: Owner.OwnerAgent,
        instruction:
          'Fix the cause of the bug and run the tests, then push and open the pull request if there is none.',
        ...GUARDED,
        entry: Entry.EntryCreated,
        column: 1,
        row: 0,
      },
      {
        identifier: 'check',
        name: 'Check',
        icon: 'test',
        owner: Owner.OwnerHuman,
        testCases: true,
        entry: Entry.EntryPullRequestOpened,
        column: 1,
        row: 1,
      },
      { ...DONE, column: 1, row: 2 },
    ],
    links: [
      ['reproduce', 'fix', ''],
      ['fix', 'check', ''],
      ['check', 'fix', 'not fixed'],
      ['check', 'done', ''],
    ],
  },
  {
    name: 'Custom',
    description: 'Start from one stage and add your own',
    icon: 'edit',
    stages: [
      {
        identifier: 'first',
        name: 'First stage',
        icon: 'stage',
        owner: Owner.OwnerAgent,
        entry: Entry.EntryCreated,
        column: 0,
        row: 0,
      },
    ],
    links: [],
    custom: true,
  },
];

/** For a stage without an agent of its own. */
export const AGENT_OF_THE_TASK: AgentChoice = {
  providerIdentifier: '',
  model: '',
  effort: '',
  mode: '',
};

/** The workflow a template makes, named in the language of the interface. */
export function workflowFrom(
  template: WorkflowTemplate,
  translate: (text: string) => string,
): Workflow {
  return {
    id: '',
    name: translate(template.name),
    icon: template.icon,
    stages: template.stages.map(
      ({ identifier, name, final, instruction, column, row, ...stage }): Stage => ({
        ...stage,
        id: identifier,
        name: translate(name),
        final: final ?? false,
        instruction: instruction ? translate(instruction) : '',
        agent: AGENT_OF_THE_TASK,
        x: FIRST_COLUMN_X + column * COLUMN_STEP,
        y: FIRST_ROW_Y + row * ROW_STEP,
      }),
    ),
    links: template.links.map(([fromStageId, toStageId, condition]) => ({
      fromStageId,
      toStageId,
      condition: condition && translate(condition),
    })),
    createdAt: new Date().toISOString(),
  };
}

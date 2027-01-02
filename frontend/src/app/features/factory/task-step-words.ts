import type { PullRequest } from '@backend/features/reviews';
import { HoldReason, type Stage } from '@backend/features/workflows';
import type { IconName } from '@shared/icon/icon';
import type { FactoryTask } from './factory-task';
import type { Phrase } from './phrase';
import type { NextStep } from './task-situation';

/** What a step is about. */
export interface StepContext {
  /** Why the task is where it is. */
  reason?: Phrase;
  /** The stage the step leads to. */
  stage?: Stage;
  pullRequest?: PullRequest;
  /** Where the pull request is, such as GitHub. */
  forge: string;
}

/** A step in words: why it is there, and what its button does. */
export interface StepWords {
  why: Phrase;
  label: Phrase;
  icon: IconName;
}

/** What has an agent go on, by what held it back. */
const CONTINUATIONS: Record<string, string> = {
  [HoldReason.HoldInterrupted]: 'Have the agent run the checks again',
  [HoldReason.HoldNotTold]: 'Give the agent its instruction',
  [HoldReason.HoldPaused]: 'Have the agent go on now',
};

export function stepWords(step: NextStep, entry: FactoryTask, context: StepContext): StepWords {
  const { reason, pullRequest, forge, stage } = context;
  const told = reason ?? phrase('');
  const number = pullRequest?.number ?? 0;
  switch (step.action) {
    case 'cancel':
      return {
        why: told,
        label: phrase('Stop the checks and keep the task here'),
        icon: 'stop',
      };
    case 'continue':
      return {
        why: told,
        label: phrase(CONTINUATIONS[entry.hold?.reason ?? ''] ?? 'Have the agent go on'),
        icon: 'play',
      };
    case 'merge':
      return {
        why: phrase(mergeReason(step, pullRequest), { number }),
        label: phrase('Open pull request #{number} on {forge}', { number, forge }),
        icon: 'pullRequest',
      };
    case 'move':
      return {
        why: reason ?? phrase(moveReason(step, entry)),
        label: phrase('Move the task to {stage}', { stage: stage?.name ?? '' }),
        icon: 'next',
      };
    case 'review':
      return {
        why: entry.stage.owner === entry.owner ? REVIEW : REVIEW_TO_MERGE,
        label: phrase('Review the changes'),
        icon: 'diff',
      };
    case 'sendBack':
      return {
        why: phrase('The agent gets what you noted on each failing case, with its screenshots'),
        label: phrase('Send the failing cases to {stage}', { stage: stage?.name ?? '' }),
        icon: 'agent',
      };
    case 'terminal':
      return {
        why: phrase('The agent asks something that only its terminal shows'),
        label: phrase('Answer in the terminal'),
        icon: 'terminal',
      };
  }
}

const REVIEW = phrase('This stage is yours: see what changed before the task moves on');
const REVIEW_TO_MERGE = phrase('The agent is done: see what it changed, then merge it');

function mergeReason({ quiet }: NextStep, pullRequest: PullRequest | undefined): string {
  if (quiet) {
    return 'Some cases do not pass yet: merging pull request #{number} ends the task all the same';
  }
  return pullRequest?.state === 'draft'
    ? 'Pull request #{number} is a draft: merge it once it is ready, to end the task'
    : 'Pull request #{number} is open: merge it to end the task';
}

function moveReason({ quiet }: NextStep, { tests }: FactoryTask): string {
  if (quiet) {
    return 'Some cases do not pass yet: the task can move on all the same';
  }
  return tests?.total
    ? 'Every case passes: the task can move on'
    : 'This stage is yours: move the task on once you are done';
}

function phrase(text: string, values: Phrase['values'] = {}): Phrase {
  return { text, values };
}

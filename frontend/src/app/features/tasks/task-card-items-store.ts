import { Injectable } from '@angular/core';
import { HiddenItemsStore } from '@core/workspace/hidden-items-store';

const HIDDEN_STORAGE_KEY = 'overdrive.task-card.hidden';

/** What the card of a task can show in the sidebar, besides its title. */
export const TASK_CARD_ITEMS = [
  {
    identifier: 'branch',
    label: 'Branch or project folder',
    hint: 'Under the title of the task',
  },
  {
    identifier: 'agent',
    label: 'Agent name',
    hint: 'The agent of the task, such as Claude Code',
  },
  {
    identifier: 'review',
    label: 'Pull request and builds',
    hint: 'The number of the pull request and how its checks go',
  },
  {
    identifier: 'size',
    label: 'Size on disk',
    hint: 'What the files of the workspace weigh, dependencies included',
  },
  {
    identifier: 'linkedProjects',
    label: 'Linked projects',
    hint: 'When other projects work on the same branch',
  },
  {
    identifier: 'team',
    label: 'Team',
    hint: 'Which task leads it, or how many tasks it leads',
  },
  {
    identifier: 'promptCache',
    label: 'Prompt cache',
    hint: 'The minutes left to write to Claude Code before its cache expires',
  },
  {
    identifier: 'projectRun',
    label: 'Running project',
    hint: 'While the project runs in the workspace of the task',
  },
  {
    identifier: 'subagents',
    label: 'Subagents',
    hint: 'How many subagents are at work',
  },
  {
    identifier: 'backgroundShells',
    label: 'Background shells',
    hint: 'How many commands the agents run in the background',
  },
  {
    identifier: 'status',
    label: 'Agent status',
    hint: 'Working, waiting for you, finished, failed or idle',
  },
  {
    identifier: 'everyAgent',
    label: 'Status of every agent',
    hint: 'With several agents open, how many are in each status. Otherwise, only the most urgent status shows.',
  },
] as const;

export type TaskCardItem = (typeof TASK_CARD_ITEMS)[number]['identifier'];

/** What the user hid from the cards of the tasks, kept on this computer. */
@Injectable({ providedIn: 'root' })
export class TaskCardItemsStore extends HiddenItemsStore<TaskCardItem> {
  constructor() {
    super(
      HIDDEN_STORAGE_KEY,
      TASK_CARD_ITEMS.map((item) => item.identifier),
    );
  }
}

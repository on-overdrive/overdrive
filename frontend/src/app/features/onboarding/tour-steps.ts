/** What the tour can point at: the value of the data-tour attribute of an element. */
export type TourAnchor = 'add-project' | 'new-worktree' | 'run' | 'review' | 'pull-requests';

export interface TourStep {
  anchor: TourAnchor;
  title: string;
  description: string;
  /** Where to find the element, told while it is not on screen. */
  whenHidden: string;
  /** The command doing the same, for its shortcut. */
  command?: string;
}

export const TOUR_STEPS: TourStep[] = [
  {
    anchor: 'add-project',
    title: 'Add a project',
    description: 'Open a folder of this computer or clone a repository. It joins the sidebar.',
    whenHidden: 'The + button is at the top of the sidebar.',
  },
  {
    anchor: 'new-worktree',
    title: 'Create a worktree',
    description:
      'Each task gets its own branch and folder, so several agents work side by side without getting in each other’s way.',
    whenHidden: 'Once you have a git project, the + button is next to its name in the sidebar.',
    command: 'task.new',
  },
  {
    anchor: 'run',
    title: 'Run the application',
    description:
      'Start the project from the worktree on screen to try the changes. Right-click the button to choose the command.',
    whenHidden: 'The play button is above each terminal of a worktree.',
  },
  {
    anchor: 'review',
    title: 'Review the code',
    description:
      'The side panel lists the changes of the task. As soon as there are some, Review opens them in full, to comment on lines and send your comments to the agent.',
    whenHidden: 'The changes are in the side panel, once a worktree is open.',
    command: 'review.open',
  },
  {
    anchor: 'pull-requests',
    title: 'Follow the pull requests',
    description:
      'The board gathers your pull requests and those waiting for your review, with the state of their builds.',
    whenHidden:
      'Connect GitHub, GitLab or Gitea in the settings: the button of the board then shows in the title bar.',
    command: 'pullRequests.board',
  },
];

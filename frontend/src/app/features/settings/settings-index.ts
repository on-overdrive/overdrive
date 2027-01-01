import { TASK_CARD_ITEMS } from '@features/tasks/task-card-items-store';
import type { SettingsSection } from './settings-sections';

/** A setting the search can find. */
export interface IndexedSetting {
  /** Its label, in English, as its page shows it. */
  label: string;
  hint?: string;
  /** The name of the tab it is on, for the pages with tabs. */
  tab?: string;
}

/**
 * The settings of each page, with the texts their page shows: a page that is
 * not on screen cannot be searched. A test finds the settings missing here.
 */
export const SETTINGS_INDEX: Partial<Record<SettingsSection, IndexedSetting[]>> = {
  general: [
    {
      label: 'Resume agents on launch',
      hint: 'Agents running at quit pick up their last session',
    },
    {
      label: 'Jump back in',
      hint: 'After six hours away, offers the latest tasks to resume',
    },
    {
      label: 'Linked tasks across projects',
      hint: 'Agents can start a task in another project, on the same branch, when a change needs it',
    },
    {
      label: 'Chat view',
      hint: 'Claude Code and Codex show as a chat instead of a terminal. The agent keeps running in its terminal, a click away when it asks something.',
    },
    {
      label: 'Hide the tool calls',
      hint: 'The chat shows what the agents say and what they do now, not each command they ran nor each file they changed',
    },
    {
      label: 'Bots',
      hint: 'Agents with a personality and a memory, that you talk to, that plan tasks and react when Overdrive opens or the computer wakes',
    },
    {
      label: 'Factory',
      hint: 'Shows the tasks of every project in the stages of a workflow. Agents move their tasks on by themselves, and start on the instruction of each stage',
    },
    {
      label: 'Color the usage bars by pace',
      hint: 'Green while the Claude limits hold at this pace, orange when they get close, red when they would be reached before the reset',
    },
    { label: 'Fetch the remotes', hint: 'Shows what each branch can pull' },
    { label: 'Language', hint: 'Auto follows the language of the computer' },
    { label: 'Stale branches' },
    {
      label: 'Detect stale branches',
      hint: 'Offers to delete the local and remote branches without a recent commit. Main, master, develop and the base branch are never offered.',
    },
    { label: 'Without a commit for', hint: 'Days since the last commit of the branch' },
    {
      label: 'Never delete',
      hint: 'Branches matching these names are never offered, nor deleted. A star stands for any characters: release/* keeps release/2.0.',
    },
    { label: 'Voice dictation' },
    {
      label: 'Dictate messages in the chat',
      hint: 'Shows the microphone of the chat. Off, Overdrive neither records nor transcribes.',
    },
    { label: 'Updates' },
    { label: 'Check for updates automatically', hint: 'Looks for a new version every few hours' },
    {
      label: 'Update channel',
      hint: 'Dev offers the next version early, less tested. Back on Stable, you keep your version until a newer stable one is out.',
    },
    {
      label: 'Wait before offering a release',
      hint: 'A release gets time to prove itself before it is offered',
    },
    {
      label: 'Install a specific version',
      hint: 'Go back to an earlier version, or pick one of the channel',
    },
  ],
  appearance: [
    { label: 'Font size', hint: 'For the interface and the terminals' },
    {
      label: 'Animations',
      hint: 'Dialogs, menus and messages move in as they appear, unless the system asks for less motion.',
    },
    { label: 'Themes' },
    { label: 'Fonts' },
    { label: 'Interface font', hint: 'Used for the text of the interface.' },
    { label: 'Monospace font', hint: 'Used for code and in the terminals.' },
    { label: 'Task cards' },
    ...TASK_CARD_ITEMS.map(({ label, hint }) => ({ label, hint })),
  ],
  tokenUsage: [
    { label: 'Activity' },
    { label: 'Prompt cache' },
    {
      label: 'Read from the cache',
      hint: 'The share of the tokens sent to Claude that its cache already held, at a fraction of the price.',
    },
    { label: 'Merged pull requests' },
    { label: 'Average cost of a merged pull request' },
  ],
  worktreeHooks: [
    {
      label: 'Offer a hook when a project is added',
      hint: 'Have the default agent write it, or copy the hook of another project.',
    },
  ],
  notifications: [
    { label: 'Notifications', hint: 'Turns them all on or off; choose them one by one below' },
    { label: 'Notify me of' },
    { label: 'Imported sounds', hint: 'Choose them in the menus above' },
    { label: 'System permission', hint: 'The system lets notifications through' },
    { label: 'Questions', hint: 'An agent waits for your answer' },
    { label: 'Finished turns', hint: 'An agent finished its turn' },
    { label: 'Agent failures', hint: 'An agent stopped with an error' },
    { label: 'SSH requests', hint: 'An agent asks to use an SSH connection' },
    { label: 'Builds', hint: 'A build of a branch ended' },
    { label: 'Pull requests', hint: 'A pull request of the board changed' },
    { label: 'Automatic merges', hint: 'A pull request was merged for you' },
    { label: 'Failed scripts', hint: 'A script exited with an error' },
    {
      label: 'Heavy token usage',
      hint: 'Claude Code may reach its 5-hour or weekly limit before the reset, with the conversations responsible.',
    },
    { label: '5-hour limit', hint: 'Warns when the pace would reach it before the reset.' },
    { label: 'Weekly limit', hint: 'Warns when the pace would reach it before the reset.' },
    {
      label: 'Warn from',
      hint: 'The share of the limit expected at the reset, at the current pace.',
    },
  ],
  agents: [
    {
      label: 'Default agent',
      hint: 'New tasks start with it; the new task dialog can still pick another',
    },
    {
      label: 'Start an agent from the branch of a project',
      hint: 'Clicking the branch in the sidebar opens an agent when none runs there, instead of a terminal',
    },
    { label: 'Built-in agents' },
    {
      label: 'Check now',
      hint: 'Read at launch and every six hours, from where each agent publishes its releases.',
    },
    {
      label: 'Claude accounts',
      tab: 'Claude Code',
      hint: 'Each account keeps its own sign-in, settings and conversations, in a folder of its own. A conversation always goes on with the account it began with; the Transfer button hands one over to another account.',
    },
    { label: 'Account of each project', tab: 'Claude Code' },
    {
      label: 'Offer this agent',
      hint: 'Turned off, it is no longer offered for new tasks, new agents or transfers. It stays installed, and its conversations still resume.',
      tab: 'Claude Code',
    },
    { label: 'Mode', tab: 'Claude Code' },
    {
      label: 'Sandbox',
      hint: 'Experimental, for Claude Code only. The commands it runs can write only to the worktree, its git repository, temporary folders and package caches, and cannot read your credentials. The agent does not start if the sandbox cannot.',
      tab: 'Claude Code',
    },
    {
      label: 'Commands allowed outside the sandbox',
      hint: 'Agents ask before each command',
      tab: 'Claude Code',
    },
    { label: 'Model', tab: 'Claude Code' },
    { label: 'More flags', tab: 'Claude Code' },
    { label: 'Custom agents', hint: 'Any other command line agent, run in a terminal' },
  ],
  tokenSavings: [
    { label: 'Resuming a conversation' },
    {
      label: 'Conversation with an expired cache',
      hint: 'Agents cache a conversation for a few minutes, up to an hour. Once the cache expires, resuming reads the whole conversation again at the full price.',
    },
    {
      label: 'Large conversation',
      hint: 'Every message of a large conversation reads its whole context again',
    },
    { label: 'Large from', hint: 'Tokens in the context of the conversation' },
    {
      label: 'Summary in the new session',
      hint: 'A new session started instead of a resume reads the end of the previous conversation, taken from its transcript without asking any model',
    },
    { label: 'Running agents' },
    {
      label: 'Compact automatically at',
      hint: 'The agent sums the conversation up once its context fills this much. Earlier keeps each message cheaper but forgets details sooner. Claude Code is told at launch; Overdrive asks Codex at the end of a turn. OpenCode and Pi keep their own setting.',
    },
    {
      label: 'Leave out the Overdrive tools',
      hint: 'Every message carries the definitions of the MCP tools of an agent. Without them, agents still reach the SSH connections through the Overdrive command line.',
    },
    {
      label: 'Overdrive tools',
      hint: 'Turn off the tools your agents do not need: each one costs tokens in every message. Agents started earlier keep theirs until they start again.',
    },
    {
      label: 'Pause automatic work at',
      hint: 'Scheduled tasks and the babysitter wait while the 5-hour or 7-day usage of Claude is this high, then go on. Only the limits of Claude are known.',
    },
    { label: 'Budgets' },
    {
      label: 'Budget of an automatic run',
      hint: 'For each run of a scheduled task, or of a bot working in the background, at the API prices. Only Claude Code tells what it spends.',
    },
    { label: 'Stop the agent at its budget' },
    {
      label: 'Budget of a task',
      hint: 'Warns each time a task you work on spends this much more, all its conversations together. It never stops an agent.',
    },
  ],
  scripts: [
    {
      label: 'Open the scripts panel when a script starts',
      hint: 'Applies to the scripts that run on their own',
    },
  ],
  gitServer: [
    {
      label: 'Pull request board',
      hint: 'The pull requests you wrote and the ones you review, from the title bar',
    },
    {
      label: 'Check the pull requests',
      hint: 'Overdrive reads your GitHub, GitLab and Gitea pull requests in the background, even when the window is not in front',
    },
    {
      label: 'Pull request notifications',
      hint: 'A review requested, new feedback, commits after your review, checks failing or passing, or conflicts',
    },
    {
      label: 'Review prompt',
      hint: 'The context of the task of an agent reviewing a pull request from the board. The placeholders take the values of the pull request:',
    },
    {
      label: 'First instruction',
      hint: 'What the agent is told when the review starts right away',
    },
    {
      label: 'Babysat pull requests',
      hint: 'Turned on from the review card of a task: Overdrive rebases the branch and has its agent fix conflicts, failing checks and review feedback',
    },
    {
      label: 'Automatic merge',
      hint: 'Turned on from the review card of a task: Overdrive merges the pull request once it meets these rules',
    },
    {
      label: 'Approvals required',
      hint: 'Reviewers who approved the latest commit, the author left out',
    },
    {
      label: 'Wait for passing checks',
      hint: 'Every check of the latest commit passed: none failing, none running',
    },
    { label: 'Merge without any check', hint: 'A repository without a pipeline still merges' },
    {
      label: 'Wait while changes are requested',
      hint: 'A reviewer asking for changes holds the merge',
    },
    { label: 'Merge method' },
    { label: 'Delete the branch after the merge' },
    { label: 'GitHub', tab: 'GitHub' },
    { label: 'GitLab', tab: 'GitLab' },
    { label: 'Gitea', tab: 'Gitea' },
  ],
  continuousIntegration: [
    { label: 'Jenkins', tab: 'Jenkins' },
    { label: 'Jobs', tab: 'Jenkins' },
    { label: 'Sonar', tab: 'Sonar' },
    { label: 'Sonar projects', tab: 'Sonar' },
  ],
  issues: [
    { label: 'Jira', tab: 'Jira' },
    { label: 'Linear', tab: 'Linear' },
  ],
  ssh: [{ label: 'Allowed without asking' }],
};

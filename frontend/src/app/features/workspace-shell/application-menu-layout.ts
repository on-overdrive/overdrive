/** The entries macOS runs itself, as the backend names them. */
export type NativeRole =
  | 'separator'
  | 'services'
  | 'about'
  | 'hide'
  | 'hideOthers'
  | 'showAll'
  | 'quit'
  | 'closeWindow'
  | 'undo'
  | 'redo'
  | 'cut'
  | 'copy'
  | 'paste'
  | 'delete'
  | 'selectAll'
  | 'reload'
  | 'fullScreen'
  | 'minimize'
  | 'zoom'
  | 'bringAllToFront';

/** An entry of a menu: one of macOS, or a command of the registry. */
export type MenuEntry =
  | { role: NativeRole; label: string }
  | {
      command: string;
      /** Left out, not only disabled, while its command is not available. */
      optional?: boolean;
    };

export interface MenuLayout {
  label: string;
  role?: 'windowMenu';
  entries: MenuEntry[];
}

const SEPARATOR: MenuEntry = { role: 'separator', label: '' };

/** The menu bar of macOS. The first menu shows the name of the application. */
export const APPLICATION_MENUS: MenuLayout[] = [
  {
    label: 'Overdrive',
    entries: [
      { role: 'about', label: 'About Overdrive' },
      { command: 'updates.check' },
      SEPARATOR,
      { command: 'settings.open' },
      { command: 'settings.shortcuts' },
      SEPARATOR,
      { role: 'services', label: 'Services' },
      SEPARATOR,
      { role: 'hide', label: 'Hide Overdrive' },
      { role: 'hideOthers', label: 'Hide the others' },
      { role: 'showAll', label: 'Show all' },
      SEPARATOR,
      { role: 'quit', label: 'Quit Overdrive' },
    ],
  },
  {
    label: 'File',
    entries: [
      { command: 'workspace.newAgent' },
      { command: 'workspace.newTerminal' },
      { command: 'task.new' },
      SEPARATOR,
      { command: 'project.open' },
      { command: 'project.clone' },
      SEPARATOR,
      { command: 'file.find' },
      { command: 'search.open' },
      SEPARATOR,
      { role: 'closeWindow', label: 'Close the window' },
    ],
  },
  {
    label: 'Edit',
    entries: [
      { role: 'undo', label: 'Undo' },
      { role: 'redo', label: 'Redo' },
      SEPARATOR,
      { role: 'cut', label: 'Cut' },
      { role: 'copy', label: 'Copy' },
      { role: 'paste', label: 'Paste' },
      { role: 'delete', label: 'Delete' },
      { role: 'selectAll', label: 'Select all' },
    ],
  },
  {
    label: 'View',
    entries: [
      { command: 'palette.open' },
      SEPARATOR,
      { command: 'sidebar.projects' },
      { command: 'sidebar.branches' },
      { command: 'sidebar.bots', optional: true },
      { command: 'sidebar.compact' },
      SEPARATOR,
      { command: 'pullRequests.board' },
      { command: 'factory.open', optional: true },
      SEPARATOR,
      { command: 'panel.toggle' },
      { command: 'panel.changes' },
      { command: 'panel.graph' },
      { command: 'panel.sessions' },
      { command: 'scripts.panel' },
      SEPARATOR,
      { command: 'appearance.increaseFontSize' },
      { command: 'appearance.decreaseFontSize' },
      { command: 'appearance.cycle' },
      SEPARATOR,
      { role: 'reload', label: 'Reload' },
      { role: 'fullScreen', label: 'Full screen' },
    ],
  },
  {
    label: 'Task',
    entries: [
      { command: 'task.resume' },
      { command: 'task.stop' },
      SEPARATOR,
      { command: 'review.open' },
      { command: 'panel.commit' },
      SEPARATOR,
      { command: 'project.run' },
      { command: 'project.configureRun' },
      { command: 'scripts.run' },
      SEPARATOR,
      { command: 'schedules.open' },
      SEPARATOR,
      { command: 'task.next' },
      { command: 'task.previous' },
    ],
  },
  {
    label: 'Terminal',
    entries: [
      { command: 'pane.splitRight' },
      { command: 'pane.splitDown' },
      SEPARATOR,
      { command: 'pane.next' },
      { command: 'pane.previous' },
      { command: 'tab.next' },
      { command: 'tab.previous' },
      SEPARATOR,
      { command: 'ports.open' },
    ],
  },
  {
    label: 'Window',
    role: 'windowMenu',
    entries: [
      { role: 'minimize', label: 'Minimize' },
      { role: 'zoom', label: 'Zoom' },
      SEPARATOR,
      { role: 'bringAllToFront', label: 'Bring all to front' },
    ],
  },
  {
    label: 'Help',
    entries: [
      { command: 'general.gettingStarted' },
      { command: 'general.tour' },
      SEPARATOR,
      { command: 'help.website' },
      { command: 'help.releases' },
      { command: 'help.reportIssue' },
    ],
  },
];

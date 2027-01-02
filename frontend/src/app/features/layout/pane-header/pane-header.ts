import { Component, input, output } from '@angular/core';
import { TerminalRole, type Task } from '@backend/domain';
import { TeamLink } from '@features/tasks/team-link/team-link';
import { AgentSandboxButton } from '../agent-sandbox-button';
import { PaneAccount } from '../pane-account/pane-account';
import { SharedFolderLink } from '../shared-folder-link/shared-folder-link';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { PromptCacheBadge } from '@shared/prompt-cache-badge/prompt-cache-badge';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { AgentCache } from '@core/workspace/prompt-caches';

const ROLE_LABELS: Record<string, string> = {
  [TerminalRole.TerminalRoleAgent]: 'Agent',
  [TerminalRole.TerminalRoleShell]: 'Shell',
  [TerminalRole.TerminalRoleSetup]: 'Setup',
  [TerminalRole.TerminalRoleScript]: 'Script',
};

/** The thin bar above a terminal pane: its role, running the project and split actions. */
@Component({
  selector: 'app-pane-header',
  imports: [
    AgentIcon,
    AgentSandboxButton,
    Icon,
    IconButton,
    PaneAccount,
    PromptCacheBadge,
    SharedFolderLink,
    TeamLink,
    TranslatePipe,
  ],
  templateUrl: './pane-header.html',
  styleUrl: './pane-header.css',
})
export class PaneHeader {
  readonly role = input.required<TerminalRole>();
  readonly detail = input('');
  /** The provider of the agent, for its icon. */
  readonly provider = input('');
  /** The workspace of the pane and its terminal, to tell who leads whom. */
  readonly task = input<Task | undefined>(undefined);
  readonly terminalId = input('');
  readonly closable = input(true);
  /** Whether the tab shows several panes, so one can cover the others. */
  readonly split = input(false);
  /** Whether the shortcuts of the panes act on this one. */
  readonly focused = input(false);
  readonly fullScreen = input(false);
  /** Whether the work of this pane's agent can go to another one. */
  readonly transferable = input(false);
  /** Whether the project of the workspace can run from here. */
  readonly runnable = input(false);
  /** Whether the project of the workspace is running. */
  readonly projectRunning = input(false);
  /** The warm prompt cache of the agent of the pane, if any. */
  readonly promptCache = input<AgentCache | undefined>(undefined);
  readonly now = input(0);
  /** The view of an agent pane that has a chat: the one on screen; empty for none. */
  readonly view = input<'' | 'chat' | 'terminal'>('');
  readonly viewToggled = output<void>();
  readonly splitRight = output<void>();
  readonly splitDown = output<void>();
  readonly closed = output<void>();
  readonly fullScreenToggled = output<void>();
  readonly transferred = output<void>();
  readonly ran = output<void>();
  readonly runStopped = output<void>();
  /** The menu of the run button: run, stop, configure. */
  readonly runMenu = output<MouseEvent>();

  protected roleLabel(): string {
    return ROLE_LABELS[this.role()] ?? this.role();
  }
}

import { Component, input, output } from '@angular/core';
import { TerminalRole, type Task } from '@backend/domain';
import { TeamLink } from '@features/tasks/team-link';
import { AgentSandboxButton } from './agent-sandbox-button';
import { PaneAccount } from './pane-account';
import { SharedFolderLink } from './shared-folder-link';
import { AgentIcon } from '@shared/agent-icon';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { PromptCacheBadge } from '@shared/prompt-cache-badge';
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
  template: `
    @if (role() === 'agent') {
      <app-agent-icon [provider]="provider()" [size]="14" />
    } @else {
      <app-icon name="terminal" [size]="14" />
    }
    <span class="label">{{ roleLabel() }}</span>
    @if (detail()) {
      <span class="detail">{{ detail() }}</span>
    }
    @if (role() === 'agent' && task(); as task) {
      <app-pane-account [task]="task" [terminalId]="terminalId()" [provider]="provider()" />
      <app-team-link
        [task]="task"
        [terminalId]="terminalId()"
        (mousedown)="$event.stopPropagation()"
      />
      <app-shared-folder-link
        [task]="task"
        [terminalId]="terminalId()"
        (mousedown)="$event.stopPropagation()"
      />
    }
    <span class="spacer"></span>
    @if (view()) {
      <button
        type="button"
        class="view-switch"
        [title]="(view() === 'chat' ? 'Show the terminal of the agent' : 'Show the chat') | t"
        (click)="viewToggled.emit()"
      >
        <app-icon [name]="view() === 'chat' ? 'terminal' : 'comment'" [size]="12" />
        {{ (view() === 'chat' ? 'Terminal' : 'Chat') | t }}
      </button>
    }
    @if (promptCache(); as cache) {
      <app-prompt-cache-badge
        [expiresAt]="cache.expiresAt"
        [lifetimeMinutes]="cache.lifetimeMinutes"
        [now]="now()"
        [title]="
          'Warm prompt cache of this agent ({lifetime} min): its next request reads the conversation from the cache'
            | t: { lifetime: cache.lifetimeMinutes }
        "
      />
    }
    @if (runnable()) {
      @if (projectRunning()) {
        <app-icon-button
          data-tour="run"
          icon="stop"
          label="Stop the project"
          [size]="14"
          (pressed)="runStopped.emit()"
          (contextmenu)="runMenu.emit($event)"
        />
      } @else {
        <app-icon-button
          data-tour="run"
          icon="play"
          label="Run the project (right-click to configure)"
          [size]="14"
          (pressed)="ran.emit()"
          (contextmenu)="runMenu.emit($event)"
        />
      }
    }
    @if (transferable()) {
      <app-icon-button
        icon="share"
        label="Transfer to another agent"
        [size]="14"
        (pressed)="transferred.emit()"
      />
    }
    @if (role() === 'agent' && task(); as task) {
      <app-agent-sandbox-button
        [taskId]="task.id"
        [terminalId]="terminalId()"
        [provider]="provider()"
      />
    }
    <app-icon-button
      icon="splitRight"
      label="Split right"
      [size]="14"
      (pressed)="splitRight.emit()"
    />
    <app-icon-button icon="splitDown" label="Split down" [size]="14" (pressed)="splitDown.emit()" />
    @if (split()) {
      <app-icon-button
        [icon]="fullScreen() ? 'leaveFullScreen' : 'fullScreen'"
        [label]="fullScreen() ? 'Leave full screen' : 'Full screen'"
        [size]="14"
        (pressed)="fullScreenToggled.emit()"
      />
    }
    @if (closable()) {
      <app-icon-button icon="close" label="Close the pane" [size]="14" (pressed)="closed.emit()" />
    }
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      height: 28px;
      padding: 0 var(--space-2) 0 var(--space-4);
      background: var(--color-terminal-background);
      color: var(--color-text-muted);
      font-size: var(--text-xs);
    }
    /* The header is the handle that moves the pane. WebView2 draws its own
     * "grab" hand, which looks translucent: "move" is the system's cursor. */
    :host[draggable='true'] {
      cursor: move;
    }
    :host-context(.focused) {
      color: var(--color-text-strong);
    }
    .label {
      font-weight: 500;
    }
    .detail {
      color: var(--color-text-subtle);
    }
    .spacer {
      flex: 1;
    }
    .view-switch {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      height: 22px;
      padding: 0 var(--space-3);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-sm);
      background: none;
      color: inherit;
      font: inherit;
      cursor: pointer;
    }
    .view-switch:hover {
      border-color: var(--color-border-strong);
      color: var(--color-text-strong);
    }
  `,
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

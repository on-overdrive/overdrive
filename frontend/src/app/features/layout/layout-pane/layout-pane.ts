import { Component, ElementRef, computed, effect, inject, input, untracked } from '@angular/core';
import {
  LayoutNodeKind,
  SplitDirection,
  TaskStatus,
  TerminalRole,
  type LayoutNode,
  type Task,
} from '@backend/domain';
import { Service as SessionsService } from '@backend/features/sessions';
import { SandboxSettingStore } from '@core/workspace/sandbox-setting-store';
import { ToastStore } from '@core/notifications/toast-store';
import { PromptCacheStore } from '@core/workspace/prompt-cache-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { RunAddressCard } from '@features/project-run/run-address-card/run-address-card';
import type { ShellToStart } from '@features/terminal/terminal-session';
import { TerminalView } from '@features/terminal/terminal-view/terminal-view';
import { ChatPreferenceStore } from '@features/chat/chat-preference-store';
import { ChatView } from '@features/chat/chat-view/chat-view';
import { ContextUsage } from '@features/task-view/context-usage/context-usage';
import { AgentsStore } from '@core/workspace/agents-store';
import { AgentLauncherOverlay } from '../agent-launcher-overlay/agent-launcher-overlay';
import { LayoutsStore } from '../layouts-store';
import { PaneHeader } from '../pane-header/pane-header';
import { PaneDropZone } from '../pane-drop-zone/pane-drop-zone';
import { PaneExitBar } from '../pane-exit-bar/pane-exit-bar';
import { PaneDrag } from '../pane-drag';
import { PaneRun } from '../pane-run';
import { TerminalStatesStore } from '../terminal-states-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { I18nStore } from '@shared/i18n/i18n-store';

/** A ring that fades out, drawn over the terminal, around a pane the user asked to see. */
const REVEAL_FLASH: Keyframe[] = [
  { outline: '2px solid var(--color-accent)', outlineOffset: '-2px' },
  { outline: '2px solid transparent', outlineOffset: '-2px' },
];
const REVEAL_FLASH_MILLISECONDS = 900;

/** One pane of the layout: its header and its terminal. */
@Component({
  selector: 'app-layout-pane',
  imports: [
    TranslatePipe,
    PaneHeader,
    TerminalView,
    ChatView,
    ContextUsage,
    AgentLauncherOverlay,
    PaneDropZone,
    PaneExitBar,
    RunAddressCard,
  ],
  templateUrl: './layout-pane.html',
  styleUrl: './layout-pane.css',
  host: {
    '[class.focused]': 'focused()',
    '[class.full-screen]': 'fullScreen()',
    '[inert]': 'covered()',
    '(focusin)': 'focus()',
    '(pointerdown)': 'focus()',
  },
})
export class LayoutPane {
  readonly task = input.required<Task>();
  protected readonly promptCaches = inject(PromptCacheStore);
  readonly node = input.required<LayoutNode>();

  protected readonly layouts = inject(LayoutsStore);
  protected readonly sandboxes = inject(SandboxSettingStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly tasks = inject(TasksStore);
  private readonly toasts = inject(ToastStore);
  private readonly selection = inject(SelectionStore);
  private readonly i18n = inject(I18nStore);
  private readonly agents = inject(AgentsStore);

  protected readonly paneId = computed(() => this.node().paneId ?? '');
  protected readonly role = computed(() => this.node().role ?? TerminalRole.TerminalRoleShell);
  protected readonly isAgent = computed(() => this.role() === TerminalRole.TerminalRoleAgent);
  protected readonly state = computed(() => this.terminalStates.stateOf(this.paneId()));
  protected readonly starting = computed(() => this.terminalStates.starting(this.paneId()));
  protected readonly chat = inject(ChatPreferenceStore);
  /** Whether the agent of this pane may show as a chat, when the experiment is on. */
  protected readonly chatAvailable = computed(
    () => this.isAgent() && this.chat.enabled() && this.chat.supports(this.paneId()),
  );
  /** Whether the chat covers the terminal, which keeps running under it. */
  protected readonly chatShown = computed(
    () => this.chatAvailable() && this.state().exists && !this.chat.showsTerminal(this.paneId()),
  );
  /** Counts the requests to show this pane, so each one flashes it and takes the focus. */
  protected readonly revealCount = computed(() => {
    const revealed = this.layouts.revealed();
    return revealed?.paneId === this.paneId() ? revealed.count : 0;
  });
  protected readonly focused = computed(
    () => this.layouts.focusedPane()[this.task().id] === this.paneId(),
  );
  /** Whether other panes share the tab. */
  protected readonly inSplit = computed(
    () => this.layouts.activeRoot(this.task().id)?.kind === LayoutNodeKind.LayoutNodeKindSplit,
  );
  private readonly fullScreenPane = computed(() => this.layouts.fullScreenPane(this.task().id));
  protected readonly fullScreen = computed(() => this.fullScreenPane() === this.paneId());
  /** Whether another pane covers this one, which keeps running under it. */
  protected readonly covered = computed(() => !!this.fullScreenPane() && !this.fullScreen());
  protected readonly preparing = computed(
    () => this.task().status === TaskStatus.TaskStatusCreating,
  );

  /** A shell pane starts its shell from its view, at the right size. */
  protected readonly isShell = computed(() => this.role() === TerminalRole.TerminalRoleShell);
  protected readonly shellToStart = computed<ShellToStart | undefined>(() => {
    const task = this.task();
    const paneId = this.paneId();
    return this.isShell() && task.worktreePath
      ? {
          taskId: task.id,
          workingDirectory: task.worktreePath,
          shellIdentifier: this.node().shellIdentifier ?? '',
          started: () => this.terminalStates.markStarted(paneId),
        }
      : undefined;
  });
  /** A shell running an agent the user started reads as an agent. */
  protected readonly headerRole = computed(() =>
    this.state().detectedProvider ? TerminalRole.TerminalRoleAgent : this.role(),
  );
  /** The provider of the agent pane, or of the agent detected in a shell. */
  protected readonly provider = computed(() =>
    this.isAgent()
      ? this.node().providerIdentifier || this.task().providerIdentifier
      : this.state().detectedProvider,
  );
  protected readonly detectedAgent = computed(() => {
    const provider = this.state().detectedProvider;
    return provider ? this.agents.displayName(provider) : '';
  });

  /** The run of the project in this pane, and the repair of what failed in it. */
  protected readonly run = new PaneRun({
    task: this.task,
    paneId: this.paneId,
    role: this.role,
    state: this.state,
  });
  /** Moving this pane, and taking a pane or a tab dropped on it. */
  protected readonly drag = new PaneDrag({ taskId: () => this.task().id, paneId: this.paneId });

  constructor() {
    effect(() => {
      const paneId = this.paneId();
      untracked(() => void this.terminalStates.refresh(paneId));
    });
    // A new agent in the pane may write a transcript the chat reads.
    effect(() => {
      const paneId = this.paneId();
      this.state().generation;
      untracked(() => this.chat.setSupported(paneId, true));
    });
    const host = inject(ElementRef<HTMLElement>);
    effect(() => {
      if (this.revealCount() > 0) {
        host.nativeElement.animate(REVEAL_FLASH, {
          duration: REVEAL_FLASH_MILLISECONDS,
          easing: 'ease-out',
        });
      }
    });
  }

  protected focus(): void {
    this.layouts.focus(this.task().id, this.paneId());
  }

  protected split(direction: 'right' | 'down'): void {
    const splitDirection =
      direction === 'right'
        ? SplitDirection.SplitDirectionHorizontal
        : SplitDirection.SplitDirectionVertical;
    this.layouts.split(this.task().id, this.paneId(), splitDirection);
  }

  /** Offers to hand the latest session of this pane to another agent. */
  protected async transfer(): Promise<void> {
    try {
      // Newest first.
      const sessions = (await SessionsService.List(this.task().id)) ?? [];
      const session = sessions.find((candidate) => candidate.terminalId === this.paneId());
      if (session) {
        this.selection.sessionForTransfer.set(session);
      } else {
        this.toasts.show(this.i18n.t('This agent has no session to transfer yet'));
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async close(): Promise<void> {
    await this.terminalStates.close(this.paneId());
    this.layouts.close(this.task().id, this.paneId());
  }

  protected async runAgent(resume: boolean): Promise<void> {
    try {
      const paneId = this.paneId();
      await this.terminalStates.whileStarting(paneId, () =>
        this.tasks.startAgent(this.task().id, paneId, this.node().providerIdentifier ?? '', resume),
      );
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Closing gives the pane a new view, which starts a new shell. */
  protected async restartShell(): Promise<void> {
    await this.terminalStates.close(this.paneId());
  }
}

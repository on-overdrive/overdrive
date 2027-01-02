import {
  Component,
  DestroyRef,
  computed,
  effect,
  inject,
  input,
  linkedSignal,
  output,
  signal,
  untracked,
} from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { Kind, Service as AssistantService, type Answer } from '@backend/features/assistant';
import { readFailure } from '@core/runtime/failure';
import { AgentsStore } from '@core/workspace/agents-store';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ShortcutPopupTrigger } from '@shared/shortcut-popup-trigger';

/** The kind of help the backend gives for each use of the panel. */
const ASSISTANT_KINDS = {
  script: Kind.KindScript,
  worktreeHook: Kind.KindWorktreeHook,
  runCommand: Kind.KindRunCommand,
} as const;

type AssistantKind = keyof typeof ASSISTANT_KINDS;

/**
 * What the agent is asked when the user only presses Ask, for the kinds whose
 * request needs no words of the user. Translated, so the agent answers in the
 * language of the interface.
 */
const PREPROMPTS: Partial<Record<AssistantKind, string>> = {
  runCommand: 'Find how this project starts for development and write the command that runs it',
  worktreeHook:
    'Write the hook that prepares a new worktree: copy the untracked files it needs, such as .env, from the main checkout, then install the dependencies',
};

/** What the agent is asked when the script failed, along with what it printed. */
const FIX_PREPROMPT = 'The script failed when I ran it: find why from its output and fix it';

/**
 * Asks the default agent to write a script or a worktree hook. It only
 * proposes: the user decides whether to use the answer. Where a kind has a
 * preprompt, the panel is a single Ask button; the user can unfold it to
 * change what the agent is asked. Given a terminal where the script failed,
 * it asks at once to fix the script from what it printed.
 */
@Component({
  selector: 'app-assistant-panel',
  imports: [NgTemplateOutlet, TranslatePipe, AgentIcon, Icon, ShortcutPopupTrigger],
  templateUrl: './assistant-panel.html',
  styleUrl: './assistant-panel.css',
})
export class AssistantPanel {
  readonly kind = input.required<AssistantKind>();
  /** The script as it is now, which the answer replaces. */
  readonly current = input('');
  readonly interpreter = input('');
  /** Lets the agent read the repository of a project. */
  readonly projectId = input('');
  /** The terminal where the current script failed, empty for none. */
  readonly failedTerminalId = input('');
  /** The script the user chose to use. */
  readonly accepted = output<string>();

  protected readonly agents = inject(AgentsStore);
  protected readonly provider = computed(() => this.agents.defaultProvider());
  private readonly i18n = inject(I18nStore);
  /**
   * The failure the next request is about; once the user takes a proposal,
   * the script on screen is no longer the one that failed.
   */
  private readonly failedTerminal = linkedSignal(() => this.failedTerminalId());
  /** What the agent is asked by default, empty for the kinds that need a request. */
  protected readonly preprompt = computed(() => {
    const preprompt = this.failedTerminal() ? FIX_PREPROMPT : PREPROMPTS[this.kind()];
    return preprompt ? this.i18n.t(preprompt) : '';
  });
  /** Whether the request shows; always for the kinds without a preprompt. */
  protected readonly expanded = linkedSignal(() => !this.preprompt());
  protected readonly question = linkedSignal(() => this.preprompt());
  protected readonly answer = signal<Answer | undefined>(undefined);
  protected readonly failure = signal('');
  protected readonly pending = signal(false);
  private request: ReturnType<typeof AssistantService.Ask> | undefined;

  constructor() {
    inject(DestroyRef).onDestroy(() => this.cancel());
    // The user asked for the fix when they opened the panel on a failure.
    effect(() => {
      if (this.failedTerminal()) {
        untracked(() => void this.ask());
      }
    });
  }

  protected async ask(): Promise<void> {
    // Folded away, an emptied request falls back on the preprompt.
    const question = this.question().trim() || this.preprompt();
    if (this.pending() || !question) {
      return;
    }
    // A follow-up builds on the proposal on screen.
    const current = this.answer()?.script || this.current();
    this.pending.set(true);
    this.failure.set('');
    const request = AssistantService.Ask({
      kind: ASSISTANT_KINDS[this.kind()],
      question,
      current,
      interpreter: this.interpreter(),
      projectId: this.projectId(),
      providerIdentifier: this.provider(),
      failedTerminalId: this.failedTerminal(),
    });
    this.request = request;
    try {
      const answer = await request;
      if (this.request === request) {
        this.answer.set(answer);
        this.question.set(this.preprompt());
      }
    } catch (error) {
      if (this.request === request) {
        this.failure.set(readFailure(error).message);
      }
    } finally {
      if (this.request === request) {
        this.request = undefined;
        this.pending.set(false);
      }
    }
  }

  protected cancel(): void {
    const request = this.request;
    this.request = undefined;
    this.pending.set(false);
    void request?.cancel();
  }

  protected use(script: string): void {
    this.accepted.emit(script);
    this.answer.set(undefined);
    this.failedTerminal.set('');
  }
}

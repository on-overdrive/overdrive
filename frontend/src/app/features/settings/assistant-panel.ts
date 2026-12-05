import { Component, DestroyRef, computed, inject, input, output, signal } from '@angular/core';
import { Kind, Service as AssistantService, type Answer } from '@backend/features/assistant';
import { readFailure } from '@core/runtime/failure';
import { AgentsStore } from '@core/workspace/agents-store';
import { AgentIcon } from '@shared/agent-icon';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The kind of help the backend gives for each use of the panel. */
const ASSISTANT_KINDS = {
  script: Kind.KindScript,
  worktreeHook: Kind.KindWorktreeHook,
  runCommand: Kind.KindRunCommand,
} as const;

/**
 * Asks the default agent to write a script or a worktree hook. It only
 * proposes: the user decides whether to use the answer.
 */
@Component({
  selector: 'app-assistant-panel',
  imports: [TranslatePipe, AgentIcon, Icon],
  template: `
    <header>
      <app-agent-icon [provider]="provider()" [size]="16" />
      <span class="title">
        {{ 'Ask {agent}' | t: { agent: agents.displayName(provider()) } }}
      </span>
      <ng-content />
    </header>
    <textarea
      class="text-input"
      rows="2"
      [attr.aria-label]="'What should it do?' | t"
      [placeholder]="'What should it do?' | t"
      [value]="question()"
      (input)="question.set($any($event.target).value)"
      (keydown.meta.enter)="ask()"
      (keydown.control.enter)="ask()"
    ></textarea>
    <div class="actions">
      @if (pending()) {
        <span class="status">{{ 'Writing…' | t }}</span>
        <button type="button" class="button" (click)="cancel()">{{ 'Cancel' | t }}</button>
      } @else {
        <button type="button" class="button" [disabled]="!question().trim()" (click)="ask()">
          <app-icon name="sparkle" [size]="12" /> {{ 'Ask' | t }}
        </button>
      }
    </div>
    @if (failure()) {
      <p class="failure" role="alert">{{ failure() }}</p>
    }
    @if (answer(); as answer) {
      @if (answer.explanation) {
        <p class="explanation">{{ answer.explanation }}</p>
      }
      @if (answer.script) {
        <pre><code>{{ answer.script }}</code></pre>
        <div class="actions">
          <button type="button" class="button" (click)="use(answer.script)">
            <app-icon name="check" [size]="12" /> {{ 'Use this script' | t }}
          </button>
        </div>
      }
    }
  `,
  styles: `
    :host {
      display: flex;
      flex: none;
      flex-direction: column;
      gap: var(--space-4);
      min-width: 0;
      padding: var(--space-5) var(--space-6);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
    }
    header {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
    .title {
      flex: 1;
      color: var(--color-text-strong);
      font-weight: 600;
    }
    textarea {
      height: auto;
      padding-block: var(--space-3);
      resize: vertical;
    }
    .actions {
      display: flex;
      align-items: center;
      justify-content: flex-end;
      gap: var(--space-4);
    }
    .status {
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    p {
      margin: 0;
      line-height: 1.5;
      white-space: pre-wrap;
    }
    .explanation {
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      user-select: text;
    }
    .failure {
      color: var(--color-warning);
      font-size: var(--text-sm);
    }
    pre {
      max-height: 240px;
      margin: 0;
      overflow: auto;
      padding: var(--space-4);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-field);
      font-family: var(--font-mono);
      font-size: var(--text-sm);
      user-select: text;
    }
  `,
})
export class AssistantPanel {
  readonly kind = input.required<'script' | 'worktreeHook' | 'runCommand'>();
  /** The script as it is now, which the answer replaces. */
  readonly current = input('');
  readonly interpreter = input('');
  /** Lets the agent read the repository of a project. */
  readonly projectId = input('');
  /** The script the user chose to use. */
  readonly accepted = output<string>();

  protected readonly agents = inject(AgentsStore);
  protected readonly provider = computed(() => this.agents.defaultProvider());
  protected readonly question = signal('');
  protected readonly answer = signal<Answer | undefined>(undefined);
  protected readonly failure = signal('');
  protected readonly pending = signal(false);
  private request: ReturnType<typeof AssistantService.Ask> | undefined;

  constructor() {
    inject(DestroyRef).onDestroy(() => this.cancel());
  }

  protected async ask(): Promise<void> {
    if (this.pending() || !this.question().trim()) {
      return;
    }
    // A follow-up builds on the proposal on screen.
    const current = this.answer()?.script || this.current();
    this.pending.set(true);
    this.failure.set('');
    const request = AssistantService.Ask({
      kind: ASSISTANT_KINDS[this.kind()],
      question: this.question(),
      current,
      interpreter: this.interpreter(),
      projectId: this.projectId(),
      providerIdentifier: this.provider(),
    });
    this.request = request;
    try {
      const answer = await request;
      if (this.request === request) {
        this.answer.set(answer);
        this.question.set('');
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
  }
}

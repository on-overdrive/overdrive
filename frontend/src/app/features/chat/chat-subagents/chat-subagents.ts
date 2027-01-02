import {
  Component,
  ElementRef,
  computed,
  effect,
  inject,
  input,
  signal,
  untracked,
} from '@angular/core';
import { Service as NotificationsService } from '@backend/features/notifications';
import { compactTokens } from '@core/usage/token-format';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { I18nStore } from '@shared/i18n/i18n-store';
import { IconButton } from '@shared/icon-button/icon-button';
import { MarkdownText } from '../markdown-text/markdown-text';
import type { SubagentEntry } from '../subagent-entries';

/**
 * The subagents of the agent, read from its transcript: a pill counting
 * them that opens a list above it, where each one shows its model, its
 * prompt and its result, and stops.
 */
@Component({
  selector: 'app-chat-subagents',
  imports: [Icon, IconButton, TranslatePipe, MarkdownText],
  host: {
    '(document:pointerdown)': 'closeOutside($event)',
    '(document:keydown.escape)': 'closeOnEscape($event)',
  },
  templateUrl: './chat-subagents.html',
  styleUrl: './chat-subagents.css',
})
export class ChatSubagents {
  readonly taskId = input.required<string>();
  readonly terminalId = input.required<string>();
  /** The subagents, the latest first. */
  readonly entries = input.required<SubagentEntry[]>();

  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly i18n = inject(I18nStore);
  private readonly toasts = inject(ToastStore);
  protected readonly open = signal(false);
  protected readonly expanded = signal('');
  /** The subagents asked to stop, which do before their next action. */
  protected readonly stopping = signal<ReadonlySet<string>>(new Set());
  protected readonly running = computed(() => this.entries().filter((entry) => entry.running));
  /** Whether one at work used a lot of tokens, told without opening the list. */
  protected readonly heavy = computed(() => this.running().some((entry) => entry.heavy));
  /** What the only subagent at work runs with, told without opening the list. */
  protected readonly runsWith = computed(() => {
    const running = this.running();
    return running.length === 1 ? this.joined(running[0].model, running[0].effort) : '';
  });

  constructor() {
    // One that ended may be given new work, and stopped again.
    effect(() => {
      const working = new Set(this.running().map((entry) => entry.subagentId));
      untracked(() =>
        this.stopping.update((stopping) =>
          [...stopping].every((identifier) => working.has(identifier))
            ? stopping
            : new Set([...stopping].filter((identifier) => working.has(identifier))),
        ),
      );
    });
  }

  protected detailsOf(entry: SubagentEntry): string {
    return this.joined(entry.type || 'Subagent', entry.model, entry.effort);
  }

  /** The tokens of a subagent, short: 1.2M. */
  protected tokensOf(entry: SubagentEntry): string {
    return compactTokens(this.i18n.language(), entry.tokens?.total ?? 0);
  }

  /** What the tokens of a subagent are made of. */
  protected tokenKindsOf(entry: SubagentEntry): string {
    const short = (tokens = 0) => compactTokens(this.i18n.language(), tokens);
    const kinds = this.i18n.t(
      'Input {input} · Output {output} · Cache written {written} · Cache read {read}',
      {
        input: short(entry.tokens?.input),
        output: short(entry.tokens?.output),
        written: short(entry.tokens?.cacheCreation),
        read: short(entry.tokens?.cacheRead),
      },
    );
    return entry.heavy ? `${this.i18n.t('This subagent uses a lot of tokens')}\n${kinds}` : kinds;
  }

  protected async stop(entry: SubagentEntry): Promise<void> {
    this.stopping.update((stopping) => new Set([...stopping, entry.subagentId]));
    try {
      await NotificationsService.StopSubagent(this.taskId(), this.terminalId(), entry.subagentId);
    } catch (error) {
      this.stopping.update(
        (stopping) =>
          new Set([...stopping].filter((identifier) => identifier !== entry.subagentId)),
      );
      this.toasts.showFailure(error);
    }
  }

  protected toggle(key: string): void {
    this.expanded.set(this.expanded() === key ? '' : key);
  }

  /** Escape closes the list alone, wherever the focus is: a click may not give it to the pill. */
  protected closeOnEscape(event: Event): void {
    if (this.open() && !event.defaultPrevented) {
      event.preventDefault();
      this.open.set(false);
    }
  }

  protected closeOutside(event: PointerEvent): void {
    if (this.open() && !this.host.nativeElement.contains(event.target as Node)) {
      this.open.set(false);
    }
  }

  private joined(...parts: string[]): string {
    return parts
      .filter(Boolean)
      .map((part) => this.i18n.t(part))
      .join(' · ');
  }
}

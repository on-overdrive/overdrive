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
  host: { '(document:pointerdown)': 'closeOutside($event)', '(keydown.escape)': 'open.set(false)' },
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

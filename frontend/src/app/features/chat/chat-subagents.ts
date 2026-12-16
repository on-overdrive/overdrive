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
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { I18nStore } from '@shared/i18n/i18n-store';
import { IconButton } from '@shared/icon-button';
import { MarkdownText } from './markdown-text';
import type { SubagentEntry } from './subagent-entries';

/**
 * The subagents of the agent, read from its transcript: a pill counting
 * them that opens a list above it, where each one shows its model, its
 * prompt and its result, and stops.
 */
@Component({
  selector: 'app-chat-subagents',
  imports: [Icon, IconButton, TranslatePipe, MarkdownText],
  host: { '(document:pointerdown)': 'closeOutside($event)', '(keydown.escape)': 'open.set(false)' },
  template: `
    @if (open()) {
      <div class="panel" role="dialog" [attr.aria-label]="'Subagents' | t">
        @for (entry of entries(); track entry.key) {
          <div class="entry" [class.expanded]="expanded() === entry.key">
            <div class="line">
              <button type="button" class="row" (click)="toggle(entry.key)">
                <span
                  class="state"
                  [class.running]="entry.running"
                  [class.failed]="entry.call.failed && !entry.running"
                ></span>
                <span class="text">
                  <span class="title">{{ entry.description }}</span>
                  <span class="details">{{ detailsOf(entry) }}</span>
                </span>
                <app-icon
                  [name]="expanded() === entry.key ? 'chevronDown' : 'chevronRight'"
                  [size]="12"
                />
              </button>
              @if (entry.running && entry.subagentId) {
                @if (stopping().has(entry.subagentId)) {
                  <span class="stopping">{{ 'Stopping before its next action…' | t }}</span>
                } @else {
                  <app-icon-button
                    icon="stop"
                    label="Stop this subagent"
                    tone="danger"
                    [size]="13"
                    (pressed)="stop(entry)"
                  />
                }
              }
            </div>
            @if (expanded() === entry.key) {
              <div class="body">
                @if (entry.call.subagent?.prompt; as prompt) {
                  <p class="label">{{ 'Prompt' | t }}</p>
                  <pre>{{ prompt }}</pre>
                }
                <p class="label">{{ 'Result' | t }}</p>
                @if (!entry.running) {
                  <app-markdown-text class="result" [text]="entry.call.output || '—'" />
                } @else {
                  <p class="pending">{{ 'Still working…' | t }}</p>
                }
              </div>
            }
          </div>
        }
      </div>
    }
    <button
      type="button"
      class="pill"
      [class.active]="open()"
      [attr.aria-expanded]="open()"
      (click)="open.set(!open())"
    >
      <span class="ring" [class.running]="running().length > 0"></span>
      {{
        (running().length > 0
          ? running().length === 1
            ? '1 subagent running'
            : '{count} subagents running'
          : entries().length === 1
            ? '1 subagent'
            : '{count} subagents'
        ) | t: { count: running().length || entries().length }
      }}
      @if (runsWith(); as runsWith) {
        <span class="runs-with">{{ runsWith }}</span>
      }
    </button>
  `,
  styles: `
    :host {
      position: relative;
      display: inline-block;
    }
    .pill {
      display: inline-flex;
      align-items: center;
      gap: var(--space-3);
      height: 30px;
      padding: 0 var(--space-5);
      border: 1px solid var(--color-border);
      border-radius: 999px;
      background: var(--color-surface);
      color: var(--color-text);
      font-size: var(--text-sm);
      cursor: pointer;
    }
    .pill:hover,
    .pill.active {
      border-color: var(--color-border-strong);
      color: var(--color-text-strong);
    }
    .ring {
      width: 12px;
      height: 12px;
      border: 1.5px solid var(--color-text-subtle);
      border-radius: 50%;
      background: radial-gradient(circle, var(--color-text-subtle) 2px, transparent 2.5px);
    }
    .ring.running {
      border-color: var(--color-info);
      background: radial-gradient(circle, var(--color-info) 2px, transparent 2.5px);
    }
    .panel {
      position: absolute;
      bottom: calc(100% + var(--space-3));
      left: 0;
      z-index: 5;
      width: min(480px, 80vw);
      max-height: min(420px, 55vh);
      padding: var(--space-3);
      overflow-y: auto;
      border: 1px solid var(--color-border);
      border-radius: 14px;
      background: var(--color-surface);
      box-shadow: 0 12px 32px rgb(0 0 0 / 0.35);
    }
    .row {
      display: flex;
      align-items: flex-start;
      gap: var(--space-4);
      width: 100%;
      padding: var(--space-4);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: inherit;
      text-align: left;
      cursor: pointer;
    }
    .line {
      display: flex;
      align-items: center;
      gap: var(--space-2);
    }
    .line .row {
      flex: 1;
      min-width: 0;
    }
    .stopping,
    .runs-with {
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    .stopping {
      flex: none;
      max-width: 40%;
    }
    .row:hover {
      background: var(--color-hover);
    }
    .row app-icon {
      margin-top: 4px;
      color: var(--color-text-subtle);
    }
    .state {
      flex: none;
      width: 8px;
      height: 8px;
      margin-top: 7px;
      border-radius: 50%;
      background: var(--color-success);
    }
    .state.running {
      background: var(--color-info);
      animation: pulse 1.2s ease-in-out infinite;
    }
    .state.failed {
      background: var(--color-danger);
    }
    @keyframes pulse {
      50% {
        opacity: 0.3;
      }
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: 2px;
      min-width: 0;
    }
    .title {
      overflow: hidden;
      color: var(--color-text-strong);
      font-size: var(--text-md);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .details {
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    .body {
      padding: 0 var(--space-4) var(--space-4) calc(var(--space-4) * 2 + 8px);
    }
    .label {
      margin: var(--space-3) 0 var(--space-2);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 600;
      text-transform: uppercase;
    }
    pre {
      max-height: 160px;
      margin: 0;
      padding: var(--space-3);
      overflow: auto;
      border-radius: var(--radius-md);
      background: var(--color-background);
      font-size: var(--text-sm);
      white-space: pre-wrap;
    }
    .result {
      display: block;
      max-height: 220px;
      overflow: auto;
      font-size: var(--text-sm);
    }
    .pending {
      margin: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
  `,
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

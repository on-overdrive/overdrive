import {
  Component,
  ElementRef,
  afterRenderEffect,
  computed,
  effect,
  inject,
  input,
  signal,
  viewChild,
} from '@angular/core';
import type { BackgroundShell } from '@backend/domain';
import {
  Service as ConversationsService,
  type BackgroundShellDetails,
} from '@backend/features/conversations';
import { ToastStore } from '@core/notifications/toast-store';
import { readFailure } from '@core/runtime/failure';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { timeSince } from '@shared/time-since';

/** How often the output of an open shell is read again. */
const OUTPUT_POLL_MILLISECONDS = 1000;
/** How close to its end the output counts as followed. */
const FOLLOW_MARGIN_PIXELS = 24;

/**
 * A command the agent runs in the background: a line that stops it, opened
 * to show the whole command and what it prints.
 */
@Component({
  selector: 'app-chat-background-shell',
  imports: [Icon, IconButton, TranslatePipe],
  template: `
    <div class="line">
      <button type="button" class="row" [attr.aria-expanded]="open()" (click)="open.set(!open())">
        <app-icon [name]="open() ? 'chevronDown' : 'chevronRight'" [size]="12" />
        <span class="live"></span>
        <span class="command">{{ shell().command }}</span>
        <span class="identifier monospace">{{ shell().id }}</span>
      </button>
      @if (stopping()) {
        <span class="note">{{ 'Stopping…' | t }}</span>
      } @else {
        <app-icon-button
          icon="stop"
          label="Stop this shell"
          tone="danger"
          [size]="13"
          (pressed)="stop()"
        />
      }
    </div>
    @if (open()) {
      <div class="body">
        @if (failure()) {
          <p class="note">{{ failure() }}</p>
        } @else if (details(); as details) {
          <p class="label">
            {{ 'Command' | t }}
            @if (started()) {
              <span class="started">{{ started() }}</span>
            }
          </p>
          <pre class="script">{{ details.script }}</pre>
          <p class="label">{{ 'Output' | t }}</p>
          @if (details.output) {
            <pre #output class="output" (scroll)="trackScroll()">{{ details.output }}</pre>
          } @else {
            <p class="note">{{ 'Nothing printed yet' | t }}</p>
          }
        }
      </div>
    }
  `,
  styles: `
    :host {
      display: block;
    }
    .line {
      display: flex;
      align-items: center;
      gap: var(--space-2);
    }
    .row {
      display: flex;
      flex: 1;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
      padding: var(--space-3);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
      text-align: left;
      cursor: pointer;
    }
    .row:hover {
      background: var(--color-hover);
    }
    .live {
      flex: none;
      width: 8px;
      height: 8px;
      border-radius: 50%;
      background: var(--color-info);
      animation: pulse 1.6s ease-in-out infinite;
    }
    .command {
      overflow: hidden;
      color: var(--color-text-strong);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .identifier {
      margin-left: auto;
      font-size: var(--text-xs);
    }
    .body {
      padding: 0 var(--space-3) var(--space-3);
    }
    .label {
      display: flex;
      justify-content: space-between;
      margin: var(--space-3) 0 var(--space-2);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 600;
    }
    .started {
      font-weight: 400;
    }
    .note {
      margin: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    pre {
      margin: 0;
      padding: var(--space-3);
      overflow: auto;
      border-radius: var(--radius-md);
      background: var(--color-background);
      color: var(--color-text);
      font-family: var(--font-mono);
      font-size: var(--text-xs);
      line-height: 1.5;
      white-space: pre-wrap;
      overflow-wrap: anywhere;
      user-select: text;
    }
    .script {
      max-height: 120px;
    }
    .output {
      max-height: 240px;
    }
    @keyframes pulse {
      50% {
        opacity: 0.35;
      }
    }
    @media (prefers-reduced-motion: reduce) {
      .live {
        animation: none;
      }
    }
  `,
})
export class ChatBackgroundShell {
  readonly terminalId = input.required<string>();
  readonly shell = input.required<BackgroundShell>();

  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  private readonly output = viewChild<ElementRef<HTMLElement>>('output');
  protected readonly open = signal(false);
  protected readonly stopping = signal(false);
  protected readonly failure = signal('');
  protected readonly details = signal<BackgroundShellDetails | undefined>(undefined);
  protected readonly started = computed(() => {
    const startedAt = this.details()?.startedAt;
    return startedAt ? timeSince(startedAt, this.i18n.language()) : '';
  });
  private following = true;

  constructor() {
    effect((onCleanup) => {
      if (!this.open()) {
        return;
      }
      const [terminalId, shellId] = [this.terminalId(), this.shell().id];
      let closed = false;
      let timer: ReturnType<typeof setTimeout> | undefined;
      const read = async (): Promise<void> => {
        try {
          const details = await ConversationsService.InspectBackgroundShell(terminalId, shellId);
          if (!closed) {
            this.details.set(details);
            this.failure.set('');
          }
        } catch (error) {
          if (!closed) {
            this.failure.set(readFailure(error).message);
          }
        }
        if (!closed) {
          timer = setTimeout(() => void read(), OUTPUT_POLL_MILLISECONDS);
        }
      };
      this.following = true;
      void read();
      onCleanup(() => {
        closed = true;
        clearTimeout(timer);
      });
    });
    // The latest lines stay in view, unless the user scrolled up to read.
    afterRenderEffect(() => {
      this.details();
      const output = this.output()?.nativeElement;
      if (output && this.following) {
        output.scrollTop = output.scrollHeight;
      }
    });
  }

  protected trackScroll(): void {
    const output = this.output()?.nativeElement;
    if (output) {
      this.following =
        output.scrollHeight - output.scrollTop - output.clientHeight < FOLLOW_MARGIN_PIXELS;
    }
  }

  /** Once stopped, the shell leaves the list. */
  protected async stop(): Promise<void> {
    this.stopping.set(true);
    try {
      await ConversationsService.StopBackgroundShell(this.terminalId(), this.shell().id);
    } catch (error) {
      this.stopping.set(false);
      this.toasts.showFailure(error);
    }
  }
}

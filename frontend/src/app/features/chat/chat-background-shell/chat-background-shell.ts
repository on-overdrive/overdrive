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
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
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
  templateUrl: './chat-background-shell.html',
  styleUrl: './chat-background-shell.css',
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

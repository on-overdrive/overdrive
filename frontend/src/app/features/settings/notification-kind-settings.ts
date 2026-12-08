import { Component, inject, input, signal } from '@angular/core';
import { Service as NotificationsService } from '@backend/features/notifications';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The kinds of notification, as the backend names them, in the order shown. */
const KINDS = [
  { key: 'question', label: 'Questions', hint: 'An agent waits for your answer.' },
  { key: 'finished', label: 'Finished turns', hint: 'An agent finished its turn.' },
  { key: 'failure', label: 'Agent failures', hint: 'An agent stopped with an error.' },
  { key: 'ssh', label: 'SSH requests', hint: 'An agent asks to use an SSH connection.' },
  { key: 'script', label: 'Failed scripts', hint: 'A script exited with an error.' },
  { key: 'build', label: 'Builds', hint: 'A build of a branch ended.' },
  { key: 'pullRequest', label: 'Pull requests', hint: 'A pull request of the board changed.' },
  { key: 'merged', label: 'Automatic merges', hint: 'A pull request was merged for you.' },
];

/**
 * A switch for each kind of notification. A kind turned off is neither shown,
 * nor played, nor kept under the bell.
 */
@Component({
  selector: 'app-notification-kind-settings',
  imports: [TranslatePipe],
  template: `
    <h3 class="card-title">{{ 'Notify me of' | t }}</h3>
    <div class="card" [class.inactive]="!active()">
      @for (kind of kinds; track kind.key) {
        <label class="row">
          <span class="row-text">
            <span class="row-label">{{ kind.label | t }}</span>
            <span class="row-hint">{{ kind.hint | t }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [attr.aria-label]="kind.label | t"
            [checked]="enabled()[kind.key] ?? true"
            [disabled]="!active()"
            (change)="change(kind.key, $any($event.target).checked)"
          />
        </label>
      }
    </div>
  `,
  styleUrl: './settings-card.css',
  styles: `
    :host {
      display: block;
    }
    .inactive {
      opacity: 0.6;
    }
  `,
})
export class NotificationKindSettings {
  /** Whether notifications are on at all; the switches wait for it otherwise. */
  readonly active = input(true);
  private readonly toasts = inject(ToastStore);
  protected readonly kinds = KINDS;
  protected readonly enabled = signal<Record<string, boolean | undefined>>({});

  constructor() {
    if (inDesktopHost()) {
      void NotificationsService.Kinds().then((kinds) => this.enabled.set(kinds ?? {}));
    }
  }

  protected async change(kind: string, enabled: boolean): Promise<void> {
    const previous = this.enabled();
    this.enabled.set({ ...previous, [kind]: enabled });
    if (!inDesktopHost()) {
      return;
    }
    try {
      await NotificationsService.SetKindEnabled(kind, enabled);
    } catch (error) {
      this.enabled.set(previous);
      this.toasts.showFailure(error);
    }
  }
}

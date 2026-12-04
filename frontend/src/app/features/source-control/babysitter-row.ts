import { Component, computed, inject, input, signal } from '@angular/core';
import type { Task } from '@backend/domain';
import { BabysitterStore } from '@core/integrations/babysitter-store';
import { ToastStore } from '@core/notifications/toast-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { timeSince } from '@shared/time-since';

/** Entries of the history shown when it is open, newest first. */
const SHOWN_ENTRIES = 8;

/**
 * Babysits the pull request of a task: a switch, where the pull request
 * stands, and what the babysitter did lately.
 */
@Component({
  selector: 'app-babysitter-row',
  imports: [TranslatePipe, Icon, IconButton],
  template: `
    <div class="row">
      <app-icon name="agent" [size]="16" [class.on]="status()" />
      <label class="text" [for]="switchId()">
        <span class="name">{{ 'Babysit' | t }}</span>
        <span class="summary">{{ summary() }}</span>
      </label>
      @if (status(); as status) {
        <app-icon-button
          icon="refresh"
          label="Check now"
          [size]="14"
          [class.spinning]="status.checking"
          [disabled]="status.checking"
          (pressed)="checkNow()"
        />
        <app-icon-button
          [icon]="showHistory() ? 'chevronDown' : 'chevronRight'"
          label="What the babysitter did"
          [size]="14"
          (pressed)="showHistory.set(!showHistory())"
        />
      }
      <input
        type="checkbox"
        class="switch"
        [id]="switchId()"
        [checked]="status() !== undefined"
        [disabled]="saving()"
        (change)="toggle($any($event.target).checked)"
      />
    </div>
    @if (showHistory() && status()) {
      <ol class="history">
        @for (entry of entries(); track $index) {
          <li [attr.data-kind]="entry.kind">
            <span class="message">{{ entry.message }}</span>
            <span class="when">{{ entry.when }}</span>
          </li>
        } @empty {
          <li class="when">{{ 'Nothing yet' | t }}</li>
        }
      </ol>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
    }
    .row {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      min-height: 32px;
    }
    .row > app-icon {
      color: var(--color-text-subtle);
    }
    .row > app-icon.on {
      color: var(--color-accent);
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-width: 0;
      cursor: pointer;
    }
    .name,
    .summary {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .name {
      color: var(--color-text-strong);
    }
    .summary {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .spinning {
      animation: spin 1s linear infinite;
    }
    .history {
      display: flex;
      flex-direction: column;
      gap: var(--space-2);
      margin: 0;
      padding: 0 0 0 calc(16px + var(--space-4));
      list-style: none;
      font-size: var(--text-xs);
    }
    .history li {
      display: flex;
      gap: var(--space-3);
      color: var(--color-text-muted);
    }
    .history li[data-kind='action'] {
      color: var(--color-text-strong);
    }
    .history li[data-kind='problem'] {
      color: var(--color-warning);
    }
    .message {
      flex: 1;
      min-width: 0;
      overflow-wrap: anywhere;
    }
    .when {
      flex: none;
      color: var(--color-text-subtle);
    }
    @keyframes spin {
      to {
        transform: rotate(360deg);
      }
    }
  `,
})
export class BabysitterRow {
  readonly task = input.required<Task>();
  private readonly babysitter = inject(BabysitterStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  protected readonly saving = signal(false);
  protected readonly showHistory = signal(false);

  protected readonly switchId = computed(() => `babysit-${this.task().id}`);
  protected readonly status = computed(() => this.babysitter.statuses()[this.task().id]);

  protected readonly summary = computed(() => {
    const status = this.status();
    if (!status) {
      return this.i18n.t('Rebase it and have the agent fix checks and feedback');
    }
    const parts = [status.waiting ? this.i18n.t('Waiting for the agent to be free') : status.state];
    if (status.checkedAt && !status.checkedAt.startsWith('0001')) {
      parts.push(
        this.i18n.t('checked {when}', {
          when: timeSince(status.checkedAt, this.i18n.language()),
        }),
      );
    }
    return parts.filter(Boolean).join(' · ');
  });

  protected readonly entries = computed(() =>
    [...(this.status()?.entries ?? [])]
      .reverse()
      .slice(0, SHOWN_ENTRIES)
      .map((entry) => ({ ...entry, when: timeSince(entry.at, this.i18n.language()) })),
  );

  protected async toggle(on: boolean): Promise<void> {
    this.saving.set(true);
    try {
      if (on) {
        await this.babysitter.babysit(this.task().id);
      } else {
        await this.babysitter.stop(this.task().id);
        this.showHistory.set(false);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.saving.set(false);
    }
  }

  protected async checkNow(): Promise<void> {
    try {
      await this.babysitter.checkNow(this.task().id);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

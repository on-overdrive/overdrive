import { Component, computed, inject, input, signal } from '@angular/core';
import type { Task } from '@backend/domain';
import { BabysitterStore } from '@core/integrations/babysitter-store';
import { ToastStore } from '@core/notifications/toast-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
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
  templateUrl: './babysitter-row.html',
  styleUrl: './babysitter-row.css',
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

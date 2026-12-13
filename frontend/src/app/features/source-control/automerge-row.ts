import { Component, computed, inject, input, signal } from '@angular/core';
import type { Task } from '@backend/domain';
import type { Blocker } from '@backend/features/automerge';
import { AutomergeStore } from '@core/integrations/automerge-store';
import { ToastStore } from '@core/notifications/toast-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { timeSince } from '@shared/time-since';

/** What each rule not met says, in English; the dictionary translates it. */
const BLOCKER_TEXTS: Record<string, string> = {
  noPullRequest: 'No pull request',
  draft: 'Still a draft',
  conflicts: 'Conflicts with its base',
  approvals: '{count} of {required} approvals',
  changesRequested: 'Changes requested',
  checksFailing: 'Checks failing',
  checksPending: 'Checks running',
  noChecks: 'No checks',
};

/** What each state of the automatic merge says. */
const STATE_TEXTS: Record<string, string> = {
  waiting: 'Merges once the rules are met',
  merged: 'Merged',
  closed: 'The pull request was closed',
  failed: 'Could not merge',
};

/**
 * Merges the pull request of a task once it meets the rules of the
 * settings: a switch, and what still holds it back.
 */
@Component({
  selector: 'app-automerge-row',
  imports: [TranslatePipe, Icon, IconButton],
  template: `
    <div class="row">
      <app-icon name="merged" [size]="16" [class.on]="status()" />
      <label class="text" [for]="switchId()" [title]="status()?.problem ?? ''">
        <span class="name">{{ 'Merge automatically' | t }}</span>
        <span class="summary" [class.problem]="status()?.state === 'failed'">{{ summary() }}</span>
      </label>
      @if (status(); as status) {
        @if (status.state !== 'merged' && status.state !== 'closed') {
          <app-icon-button
            icon="refresh"
            label="Check now"
            [size]="14"
            [class.spinning]="status.checking"
            [disabled]="status.checking"
            (pressed)="checkNow()"
          />
        }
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
  `,
  styles: `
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
    .summary.problem {
      color: var(--color-warning);
    }
    .spinning {
      animation: spin 1s linear infinite;
    }
    @keyframes spin {
      to {
        transform: rotate(360deg);
      }
    }
  `,
})
export class AutomergeRow {
  readonly task = input.required<Task>();
  private readonly automerge = inject(AutomergeStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  protected readonly saving = signal(false);

  protected readonly switchId = computed(() => `automerge-${this.task().id}`);
  protected readonly status = computed(() => this.automerge.statuses()[this.task().id]);

  protected readonly summary = computed(() => {
    const status = this.status();
    if (!status) {
      return this.describeRules();
    }
    const blockers = status.blockers ?? [];
    const parts =
      status.state === 'waiting' && blockers.length > 0
        ? blockers.map((blocker) => this.describe(blocker))
        : [this.i18n.t(STATE_TEXTS[status.state] ?? status.state)];
    if (status.state === 'failed' && status.problem) {
      parts.push(status.problem);
    }
    if (status.checkedAt && !status.checkedAt.startsWith('0001')) {
      parts.push(
        this.i18n.t('checked {when}', { when: timeSince(status.checkedAt, this.i18n.language()) }),
      );
    }
    return parts.join(' · ');
  });

  private describe(blocker: Blocker): string {
    return this.i18n.t(BLOCKER_TEXTS[blocker.code] ?? blocker.code, {
      count: blocker.count,
      required: blocker.required,
    });
  }

  /** The rules in a few words, before the switch is on. */
  private describeRules(): string {
    const rules = this.automerge.rules();
    const parts = [
      rules.minimumApprovals === 0
        ? this.i18n.t('No approval')
        : this.i18n.t(rules.minimumApprovals === 1 ? '1 approval' : '{count} approvals', {
            count: rules.minimumApprovals,
          }),
    ];
    if (rules.requirePassingChecks) {
      parts.push(this.i18n.t('passing checks'));
    }
    return parts.join(', ');
  }

  protected async toggle(on: boolean): Promise<void> {
    this.saving.set(true);
    try {
      if (on) {
        await this.automerge.enable(this.task().id);
      } else {
        await this.automerge.disable(this.task().id);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.saving.set(false);
    }
  }

  protected async checkNow(): Promise<void> {
    try {
      await this.automerge.checkNow(this.task().id);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

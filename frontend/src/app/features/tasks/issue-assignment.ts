import { inject, Injectable } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import type { TrackerIssue } from '@core/integrations/issue-trackers-store';
import { I18nStore } from '@shared/i18n/i18n-store';

/** Who an issue is assigned to, when it is someone else than the user. */
export function takenBy(issue: TrackerIssue | undefined): string {
  return issue && !issue.assignedToMe ? issue.assignee : '';
}

/** Keeps two people from working on the same issue without knowing. */
@Injectable({ providedIn: 'root' })
export class IssueAssignment {
  private readonly confirmations = inject(ConfirmationStore);
  private readonly i18n = inject(I18nStore);

  /** Asks before starting on an issue that someone else is assigned to. */
  async mayStart(issue: TrackerIssue | undefined): Promise<boolean> {
    const assignee = takenBy(issue);
    if (!issue || !assignee) {
      return true;
    }
    return this.confirmations.ask({
      title: this.i18n.t('{key} is assigned to {name}', { key: issue.key, name: assignee }),
      message: this.i18n.t('They may be working on it already. Create the task anyway?'),
      confirmLabel: 'Create anyway',
      tone: 'primary',
    });
  }
}

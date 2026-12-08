import { Injectable, signal } from '@angular/core';
import { Service as AutomergeService, type Rules, type Status } from '@backend/features/automerge';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** The rules before the backend answers, as it sets them by default. */
const DEFAULT_RULES: Rules = {
  minimumApprovals: 1,
  requirePassingChecks: true,
  allowWithoutChecks: true,
  blockOnChangesRequested: true,
  method: 'squash',
  deleteBranch: true,
};

/**
 * The pull requests Overdrive merges once they meet the rules: enough
 * approvals, passing checks, no change requested and no conflict.
 */
@Injectable({ providedIn: 'root' })
export class AutomergeStore {
  /** The automatic merge of each task that has one, by task ID. */
  readonly statuses = signal<Record<string, Status>>({});
  readonly rules = signal<Rules>(DEFAULT_RULES);

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    void this.refresh();
    void AutomergeService.Rules().then((rules) => this.rules.set(rules));
    onRuntimeEvent('automerge:changed', () => void this.refresh());
  }

  async refresh(): Promise<void> {
    const statuses = (await AutomergeService.Statuses()) ?? [];
    this.statuses.set(Object.fromEntries(statuses.map((status) => [status.taskId, status])));
  }

  async enable(taskId: string): Promise<void> {
    await AutomergeService.Enable(taskId);
    await this.refresh();
  }

  async disable(taskId: string): Promise<void> {
    await AutomergeService.Disable(taskId);
    await this.refresh();
  }

  checkNow(taskId: string): Promise<void> {
    return AutomergeService.CheckNow(taskId);
  }

  async saveRules(rules: Rules): Promise<void> {
    this.rules.set(await AutomergeService.SetRules(rules));
  }
}

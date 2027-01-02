import { Component, computed, inject, input } from '@angular/core';
import type { PullRequest } from '@backend/features/reviews';
import type { Stage } from '@backend/features/workflows';
import { openExternalUrl } from '@core/runtime/external-link';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon, type IconName } from '@shared/icon/icon';
import { pullRequestLook } from '@shared/review-states';
import { FactoryMenus } from '../factory-menus';
import { FactoryStore } from '../factory-store';
import type { FactoryTask } from '../factory-task';
import type { NextAction, NextStep } from '../task-situation';
import { TestReturns } from '../test-returns';

/** The button of an action. */
interface Look {
  label: string;
  icon: IconName;
}

const LOOKS: Record<NextAction, Look> = {
  cancel: { label: 'Cancel the checks', icon: 'stop' },
  continue: { label: 'Continue', icon: 'play' },
  merge: { label: 'Open the pull request', icon: 'pullRequest' },
  move: { label: 'Move to {stage}', icon: 'next' },
  review: { label: 'Review the changes', icon: 'diff' },
  sendBack: { label: 'Send the failing cases to {stage}', icon: 'agent' },
};

/** The one button of a task, with the state of its pull request when it is to merge. */
@Component({
  selector: 'app-task-next',
  imports: [Icon, TranslatePipe],
  templateUrl: './task-next.html',
  styleUrl: './task-next.css',
})
export class TaskNext {
  private readonly menus = inject(FactoryMenus);
  private readonly returns = inject(TestReturns);
  private readonly store = inject(FactoryStore);

  readonly entry = input.required<FactoryTask>();
  readonly step = input.required<NextStep>();
  /** The stage the button leads to, if any. */
  readonly stage = input<Stage>();
  readonly pullRequest = input<PullRequest>();

  protected readonly look = computed(() => LOOKS[this.step().action]);
  protected readonly busy = computed(
    () => this.step().action === 'sendBack' && this.returns.sending(),
  );
  /** The pull request, next to the button that opens it. */
  protected readonly toMerge = computed(() => {
    const pullRequest = this.step().action === 'merge' ? this.pullRequest() : undefined;
    const look = pullRequest && pullRequestLook(pullRequest);
    // “Open” is the verb of the buttons, and translated as such.
    return (
      look && {
        number: pullRequest.number,
        color: look.color,
        label: look.label === 'Open' ? 'Opened' : look.label,
      }
    );
  });

  protected run(): void {
    const entry = this.entry();
    switch (this.step().action) {
      case 'cancel':
        return void this.store.cancelChecks(entry);
      case 'continue':
        return void this.store.resume(entry);
      case 'merge':
        return void openExternalUrl(this.pullRequest()?.url ?? '');
      case 'move':
        return void this.store.moveTask(entry, this.stage()?.id ?? '');
      case 'review':
        return this.menus.review(entry);
      case 'sendBack':
        return void this.returns.send(entry);
    }
  }
}

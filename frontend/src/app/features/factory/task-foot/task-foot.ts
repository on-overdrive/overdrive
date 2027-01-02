import { Component, computed, inject, input } from '@angular/core';
import { openExternalUrl } from '@core/runtime/external-link';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { AGENT_CONVERSATIONS } from '../agent-conversations';
import { FactoryMenus } from '../factory-menus';
import { FactoryStore } from '../factory-store';
import type { FactoryTask } from '../factory-task';
import type { NextStep } from '../task-situation';
import { stepWords, type StepContext } from '../task-step-words';
import { TestReturns } from '../test-returns';

/** What stays under the details of a task: what to do now and why, and the way to its conversation. */
@Component({
  selector: 'app-task-foot',
  imports: [Icon, TranslatePipe],
  templateUrl: './task-foot.html',
  styleUrl: './task-foot.css',
})
export class TaskFoot {
  private readonly menus = inject(FactoryMenus);
  protected readonly conversations = inject(AGENT_CONVERSATIONS);
  private readonly returns = inject(TestReturns);
  private readonly store = inject(FactoryStore);

  readonly entry = input.required<FactoryTask>();
  /** What there is to do, if anything. */
  readonly step = input<NextStep>();
  /** What the step is about, for its words and its target. */
  readonly context = input.required<StepContext>();

  protected readonly words = computed(() => {
    const step = this.step();
    return step && stepWords(step, this.entry(), this.context());
  });
  protected readonly busy = computed(
    () => this.step()?.action === 'sendBack' && this.returns.sending(),
  );

  protected run(): void {
    const entry = this.entry();
    switch (this.step()?.action) {
      case 'cancel':
        return void this.store.cancelChecks(entry);
      case 'continue':
        return void this.store.resume(entry);
      case 'merge':
        return void openExternalUrl(this.context().pullRequest?.url ?? '');
      case 'move':
        return void this.store.moveTask(entry, this.context().stage?.id ?? '');
      case 'review':
        return void this.menus.review(entry);
      case 'sendBack':
        return void this.returns.send(entry);
      case 'terminal':
        return this.conversations.openTerminal(entry.task.id);
    }
  }
}

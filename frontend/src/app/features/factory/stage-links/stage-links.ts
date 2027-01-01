import { Component, computed, inject, input } from '@angular/core';
import { Owner, type Link, type Stage } from '@backend/features/workflows';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { FactoryStore } from '../factory-store';
import { stageIcon } from '../stage-icon';
import { withLink, withoutLink } from '../workflow-edits';

/** The stages that may follow a stage, to choose with the condition of each. */
@Component({
  selector: 'app-stage-links',
  imports: [Icon, TranslatePipe],
  templateUrl: './stage-links.html',
  styleUrl: './stage-links.css',
})
export class StageLinks {
  private readonly store = inject(FactoryStore);
  readonly stage = input.required<Stage>();

  protected readonly iconOf = stageIcon;
  protected readonly choices = computed(() => {
    const workflow = this.store.workflow();
    const from = this.stage().id;
    return (workflow?.stages ?? [])
      .filter((stage) => stage.id !== from)
      .map((stage) => ({
        stage,
        link: workflow?.links?.find(
          (link) => link.fromStageId === from && link.toStageId === stage.id,
        ),
      }));
  });

  /** With a single stage to go to, there is nothing to choose: a condition changes nothing. */
  protected readonly several = computed(
    () => this.choices().filter((choice) => choice.link).length > 1,
  );
  /** Only a stage that holds its tasks for checks has to let some go without them. */
  protected readonly checked = computed(
    () => (!!this.stage().checks || !!this.stage().latestBase) && !this.forUser(),
  );
  private readonly forUser = computed(() => this.stage().owner === Owner.OwnerHuman);
  protected readonly example = computed(() =>
    this.forUser() ? 'e.g. changes are needed' : 'e.g. the tests pass',
  );
  protected readonly hint = computed(() =>
    this.forUser()
      ? 'In your own words, or empty. Approving a task takes it to a stage without a condition first'
      : 'In your own words, or empty: the agent reads them to choose the next stage',
  );

  protected toggle(toStageId: string, linked: boolean): void {
    const link = { fromStageId: this.stage().id, toStageId, condition: '' };
    void this.store.edit((workflow) =>
      linked ? withLink(workflow, link) : withoutLink(workflow, link),
    );
  }

  protected change(link: Link, changes: Partial<Pick<Link, 'condition' | 'returns'>>): void {
    void this.store.edit((workflow) => withLink(workflow, { ...link, ...changes }));
  }
}

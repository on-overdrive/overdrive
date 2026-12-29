import { Component, computed, inject, input } from '@angular/core';
import type { Stage } from '@backend/features/workflows';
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

  protected toggle(toStageId: string, linked: boolean): void {
    const link = { fromStageId: this.stage().id, toStageId, condition: '' };
    void this.store.edit((workflow) =>
      linked ? withLink(workflow, link) : withoutLink(workflow, link),
    );
  }

  protected setCondition(toStageId: string, condition: string): void {
    const link = { fromStageId: this.stage().id, toStageId, condition: condition.trim() };
    void this.store.edit((workflow) => withLink(workflow, link));
  }
}

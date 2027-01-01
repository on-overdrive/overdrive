import { Component, input, output } from '@angular/core';
import { Owner } from '@backend/features/workflows';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { stageIcon } from '../stage-icon';
import { TaskMark } from '../task-mark/task-mark';

/** What a card shows of a stage. */
export interface CardStage {
  name: string;
  icon: string;
  owner: Owner;
  final: boolean;
}

/** What a card shows of a workflow, already in the language of the user. */
export interface CardWorkflow {
  name: string;
  icon: string;
  description?: string;
  stages: CardStage[];
}

/** A workflow to start from, with its stages. */
@Component({
  selector: 'app-workflow-card',
  imports: [TranslatePipe, Icon, TaskMark],
  templateUrl: './workflow-card.html',
  styleUrl: './workflow-card.css',
})
export class WorkflowCard {
  readonly workflow = input.required<CardWorkflow>();
  readonly disabled = input(false);
  readonly chosen = output();
  protected readonly human = Owner.OwnerHuman;
  protected readonly iconOf = stageIcon;

  protected color(stage: CardStage): string {
    if (stage.final) {
      return 'var(--color-status-completed)';
    }
    return stage.owner === Owner.OwnerHuman
      ? 'var(--color-status-waiting)'
      : 'var(--color-status-running)';
  }
}

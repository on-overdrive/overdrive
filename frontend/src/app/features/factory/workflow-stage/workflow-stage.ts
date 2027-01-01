import { Component, computed, inject, input, output } from '@angular/core';
import { Owner, type Stage } from '@backend/features/workflows';
import { AgentsStore } from '@core/workspace/agents-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { friendlyModelName } from '@shared/model-names';
import type { FactoryTask } from '../factory-task';
import { ARROW_STEPS, type Point } from '../graph-geometry';
import { stageIcon } from '../stage-icon';
import { TaskMark } from '../task-mark/task-mark';

/** A stage on the graph with a mark for each of its tasks. */
@Component({
  selector: 'app-workflow-stage',
  imports: [TranslatePipe, Icon, TaskMark],
  templateUrl: './workflow-stage.html',
  styleUrl: './workflow-stage.css',
  host: {
    '[class.selected]': 'selected()',
    '[class.human]': 'stage().owner === human && !stage().final',
    '[class.final]': 'stage().final',
    '(pointerdown)': 'onStage($event) && grabbed.emit($event)',
    '(click)': 'onStage($event) && chosen.emit()',
    '(dblclick)': 'onStage($event) && editWanted.emit()',
  },
})
export class WorkflowStage {
  private readonly projects = inject(ProjectsStore);
  private readonly agents = inject(AgentsStore);
  private readonly i18n = inject(I18nStore);

  readonly stage = input.required<Stage>();
  readonly tasks = input.required<FactoryTask[]>();
  readonly selected = input(false);
  readonly selectedTaskId = input('');
  readonly chosen = output();
  /** A double click on the stage. */
  readonly editWanted = output();
  readonly taskChosen = output<FactoryTask>();
  readonly grabbed = output<PointerEvent>();
  readonly taskGrabbed = output<{ event: PointerEvent; entry: FactoryTask }>();
  /** A right click on a task. */
  readonly taskMenuWanted = output<{ event: MouseEvent; entry: FactoryTask }>();
  /** A press on one of the handles the links are pulled from. */
  readonly linkGrabbed = output<PointerEvent>();
  readonly nudged = output<Point>();
  protected readonly sides = ['top', 'right', 'bottom', 'left'];

  protected readonly human = Owner.OwnerHuman;
  protected readonly icon = computed(() => stageIcon(this.stage().icon));
  protected readonly ownerLabel = computed(() => {
    const { final, owner, agent } = this.stage();
    if (final || owner === Owner.OwnerHuman) {
      return this.i18n.t(final ? 'End' : 'You');
    }
    if (!agent.providerIdentifier) {
      return this.i18n.t('Agent');
    }
    const name = this.agents.displayName(agent.providerIdentifier);
    return [name, agent.model && friendlyModelName(agent.model)].filter(Boolean).join(' · ');
  });

  /** Whether an event is for the stage, anywhere on it, and not for one of its tasks or handles. */
  protected onStage(event: Event): boolean {
    return !(event.target as Element).closest('.task, .handle');
  }

  protected describe(entry: FactoryTask): string {
    const project = this.projects.find(entry.task.projectId)?.name ?? '';
    return [entry.task.title, project, this.i18n.t(entry.look.label), ...this.testsOf(entry)]
      .filter(Boolean)
      .join(' · ');
  }

  private testsOf({ tests }: FactoryTask): string[] {
    if (!tests) {
      return [];
    }
    const { checked, total, failed } = tests;
    if (total === 0) {
      return [this.i18n.t('The cases to test are on their way')];
    }
    return [
      this.i18n.t('Cases checked: {checked} of {total}', { checked, total }),
      failed > 0 ? this.i18n.t('Failing: {count}', { count: failed }) : '',
    ];
  }

  protected nudge(event: KeyboardEvent): void {
    const step = ARROW_STEPS[event.key];
    if (step) {
      event.preventDefault();
      this.nudged.emit(step);
    }
  }
}

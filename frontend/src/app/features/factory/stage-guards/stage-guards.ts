import { Component, computed, inject, input, output } from '@angular/core';
import type { Stage } from '@backend/features/workflows';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';
import { ProjectChecks } from '../project-checks/project-checks';
import type { StageChanges } from '../workflow-edits';

/** The limits offered; a workflow from elsewhere may hold another one. */
const OFFERED_ROUNDS = [0, 2, 3, 5, 10];

/** What a stage of the agents asks before a task moves on, and when it stops them. */
@Component({
  selector: 'app-stage-guards',
  imports: [ProjectChecks, SelectMenu, TranslatePipe],
  templateUrl: './stage-guards.html',
  styleUrl: './stage-guards.css',
})
export class StageGuards {
  private readonly i18n = inject(I18nStore);
  readonly stage = input.required<Stage>();
  readonly changed = output<StageChanges>();

  protected readonly rounds = computed(() => this.stage().maximumRounds ?? 0);
  protected readonly roundOptions = computed<SelectMenuOption<number>[]>(() =>
    [...new Set([...OFFERED_ROUNDS, this.rounds()])]
      .sort((first, second) => first - second)
      .map((value) => ({
        value,
        label:
          value === 0 ? this.i18n.t('No limit') : this.i18n.t('{count} rounds', { count: value }),
      })),
  );
}

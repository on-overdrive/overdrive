import { Component, computed, inject, input, output } from '@angular/core';
import { AgentWork } from '@backend/domain';
import type { Catalog, WorkOptions } from '@backend/features/agents';
import { Combobox, type ComboboxOption } from '@shared/combobox';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';

/** The model and effort chosen for each kind of work. */
export type WorkChoices = Partial<Record<AgentWork, WorkOptions>>;

const KINDS: { work: AgentWork; label: string }[] = [
  { work: AgentWork.AgentWorkSchedule, label: 'Scheduled tasks' },
  { work: AgentWork.AgentWorkBot, label: 'Bots' },
  { work: AgentWork.AgentWorkReview, label: 'Pull request reviews' },
  { work: AgentWork.AgentWorkTriage, label: 'Triage of changes' },
];

/** The choices with one of them changed; an empty one is left out. */
export function withChoice(
  choices: WorkChoices,
  work: AgentWork,
  change: Partial<WorkOptions>,
): WorkChoices {
  const next = { ...choices };
  const chosen = { model: '', effort: '', ...choices[work], ...change };
  if (chosen.model.trim() || chosen.effort) {
    next[work] = chosen;
  } else {
    delete next[work];
  }
  return next;
}

/** A model and an effort for the work an agent does apart from the user's. */
@Component({
  selector: 'app-agent-work-options',
  imports: [TranslatePipe, Combobox, SelectMenu],
  template: `
    <span class="title">{{ 'Models of automatic work' | t }}</span>
    <span class="hint">{{
      'A cheaper model or a lower effort saves tokens where you do not wait for the answer. A conversation keeps its choice when it resumes; the babysitter goes on with the model of the conversation.'
        | t
    }}</span>
    @for (kind of kinds(); track kind.work) {
      <div class="kind">
        <span class="name">{{ kind.label | t }}</span>
        <app-combobox
          label="Model"
          placeholder="Same as yours"
          [monospace]="true"
          [options]="models()"
          [value]="choices()[kind.work]?.model ?? ''"
          (valueChange)="change(kind.work, { model: $event })"
        />
        @if (efforts().length > 1) {
          <app-select-menu
            [label]="'Effort' | t"
            [options]="efforts()"
            [value]="choices()[kind.work]?.effort ?? ''"
            (valueChange)="change(kind.work, { effort: $event })"
          />
        }
      </div>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
    }
    .title {
      color: var(--color-text-strong);
      font-weight: 500;
    }
    .hint {
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    .kind {
      display: grid;
      grid-template-columns: minmax(0, 1fr) minmax(0, 1.4fr) minmax(0, 1fr);
      align-items: center;
      gap: var(--space-5);
    }
    /* The menu has a width of its own, wider than its column. */
    .kind app-select-menu {
      width: 100%;
    }
    @media (max-width: 640px) {
      .kind {
        grid-template-columns: minmax(0, 1fr);
      }
    }
  `,
})
export class AgentWorkOptions {
  private readonly i18n = inject(I18nStore);
  readonly catalog = input.required<Catalog>();
  readonly choices = input.required<WorkChoices>();
  readonly choicesChange = output<WorkChoices>();

  /** The triage asks one question, which some agents cannot answer. */
  protected readonly kinds = computed(() =>
    KINDS.filter(
      ({ work }) => work !== AgentWork.AgentWorkTriage || this.catalog().answersQuestions,
    ),
  );
  protected readonly models = computed<ComboboxOption[]>(() =>
    (this.catalog().models ?? []).map((value) => ({ value })),
  );
  protected readonly efforts = computed<SelectMenuOption<string>[]>(() => [
    { value: '', label: this.i18n.t('Default effort') },
    ...(this.catalog().efforts ?? []).map((value) => ({ value, label: value })),
  ]);

  protected change(work: AgentWork, change: Partial<WorkOptions>): void {
    this.choicesChange.emit(withChoice(this.choices(), work, change));
  }
}

import { inject, Injectable } from '@angular/core';
import type { HistoryChoices, HistorySearch, MoveKind } from '@backend/features/workflows';
import { AgentsStore } from '@core/workspace/agents-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { FactoryStore } from './factory-store';
import { folded } from './folded';
import { wordsOf } from './history-lines';
import type { Phrase } from './phrase';

/**
 * The names the history shows, in the language of the user. A search looks for
 * these, which the backend does not know.
 */
@Injectable({ providedIn: 'root' })
export class HistoryNames {
  private readonly agents = inject(AgentsStore);
  private readonly factory = inject(FactoryStore);
  private readonly projects = inject(ProjectsStore);
  private readonly tasks = inject(TasksStore);
  private readonly i18n = inject(I18nStore);

  exists(taskId: string): boolean {
    return !!this.taskOf(taskId);
  }

  title(taskId: string): string {
    return this.taskOf(taskId)?.title ?? this.i18n.t('Deleted task');
  }

  project(taskId: string): string {
    return this.projects.find(this.taskOf(taskId)?.projectId ?? '')?.name ?? '';
  }

  /** Tells a task that is not in the factory any more; empty for the others. */
  absence(taskId: string): string {
    const absent = this.taskOf(taskId) && !this.factory.entryOf(taskId);
    return absent ? this.i18n.t('Not in the factory') : '';
  }

  workflow(workflowId: string): string {
    return this.factory.workflows().find(({ id }) => id === workflowId)?.name ?? '';
  }

  agent(provider: string): string {
    return provider ? this.agents.displayName(provider) : this.i18n.t('Not known');
  }

  /** What shows a text, among all that the history holds. */
  search(text: string, choices: HistoryChoices): HistorySearch {
    const wanted = folded(text).trim();
    if (!wanted) {
      return { text: '', taskIds: [], kinds: [] };
    }
    const shows = (names: string[]) => names.some((name) => folded(name).includes(wanted));
    const severalWorkflows = (choices.workflowIds ?? []).length > 1;
    return {
      text,
      taskIds: (choices.taskIds ?? []).filter((id) =>
        shows([this.title(id), this.project(id), this.absence(id)]),
      ),
      kinds: (choices.kinds ?? []).filter((kind) =>
        shows([
          ...this.eventNames(kind),
          this.agent(kind.agent),
          severalWorkflows ? this.workflow(kind.workflowId) : '',
        ]),
      ),
    };
  }

  private eventNames(kind: MoveKind): string[] {
    const { what, by, facts } = wordsOf(kind, this.factory.workflows());
    const told = ({ text, values }: Phrase) => this.i18n.t(text, values);
    return [told(what), this.i18n.t(by), ...facts.map(told)];
  }

  private taskOf(taskId: string) {
    return this.tasks.tasks().find(({ id }) => id === taskId);
  }
}

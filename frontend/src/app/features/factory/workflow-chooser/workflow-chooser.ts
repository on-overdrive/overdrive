import { Component, computed, inject, signal } from '@angular/core';
import type { Workflow } from '@backend/features/workflows';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { BlueprintLibrary } from '../blueprint-library/blueprint-library';
import { BlueprintsStore } from '../blueprints-store';
import { FactoryStore } from '../factory-store';
import { WorkflowCard } from '../workflow-card/workflow-card';
import { WorkflowHistory } from '../workflow-history/workflow-history';
import { workflowFrom, WORKFLOW_TEMPLATES, type WorkflowTemplate } from '../workflow-templates';

/** The workflows to start from, for the first one or another. */
@Component({
  selector: 'app-workflow-chooser',
  imports: [TranslatePipe, BlueprintLibrary, WorkflowCard, WorkflowHistory],
  templateUrl: './workflow-chooser.html',
  styleUrl: './workflow-chooser.css',
})
export class WorkflowChooser {
  protected readonly store = inject(FactoryStore);
  private readonly blueprints = inject(BlueprintsStore);
  private readonly i18n = inject(I18nStore);
  /** The templates, with what their cards show in the language of the user. */
  protected readonly starts = computed(() =>
    WORKFLOW_TEMPLATES.map((template) => {
      const { name, icon, stages } = workflowFrom(template, (text) => this.i18n.t(text));
      const description = this.i18n.t(template.description);
      return { template, card: { name, icon, description, stages: stages ?? [] } };
    }),
  );
  protected readonly first = computed(() => this.store.workflows().length === 0);
  /** Set while a workflow is made, so that two clicks do not make two. */
  protected readonly creating = signal(false);

  protected async choose(template: WorkflowTemplate): Promise<void> {
    this.creating.set(true);
    await this.store.create(template);
    this.creating.set(false);
  }

  protected async import(workflow: Workflow): Promise<void> {
    await this.blueprints.add(workflow);
  }
}

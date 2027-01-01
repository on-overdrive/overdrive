import { Component, inject, output } from '@angular/core';
import type { Workflow } from '@backend/features/workflows';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { BlueprintsStore } from '../blueprints-store';
import { WorkflowCard, type CardWorkflow } from '../workflow-card/workflow-card';

/** The workflows others share: in a file, or in the git repositories of the team. */
@Component({
  selector: 'app-blueprint-library',
  imports: [TranslatePipe, Icon, IconButton, WorkflowCard],
  templateUrl: './blueprint-library.html',
  styleUrl: './blueprint-library.css',
})
export class BlueprintLibrary {
  protected readonly blueprints = inject(BlueprintsStore);
  readonly chosen = output<Workflow>();

  constructor() {
    void this.blueprints.load();
  }

  protected cardOf(workflow: Workflow): CardWorkflow {
    return { ...workflow, stages: workflow.stages ?? [] };
  }
}

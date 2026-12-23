import { Component, computed, inject, signal } from '@angular/core';
import { Owner } from '@backend/features/workflows';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { FactoryStore } from '../factory-store';
import { TaskMark } from '../task-mark/task-mark';
import { WORKFLOW_TEMPLATES, type WorkflowTemplate } from '../workflow-templates';

/** The workflows to start from, for the first one or another. */
@Component({
  selector: 'app-workflow-chooser',
  imports: [TranslatePipe, Icon, TaskMark],
  templateUrl: './workflow-chooser.html',
  styleUrl: './workflow-chooser.css',
})
export class WorkflowChooser {
  protected readonly store = inject(FactoryStore);
  protected readonly templates = WORKFLOW_TEMPLATES;
  protected readonly human = Owner.OwnerHuman;
  protected readonly first = computed(() => this.store.workflows().length === 0);
  /** Set while a workflow is made, so that two clicks do not make two. */
  protected readonly creating = signal(false);

  protected async choose(template: WorkflowTemplate): Promise<void> {
    this.creating.set(true);
    await this.store.create(template);
    this.creating.set(false);
  }

  protected color(stage: WorkflowTemplate['stages'][number]): string {
    if (stage.final) {
      return 'var(--color-status-completed)';
    }
    return stage.owner === Owner.OwnerHuman
      ? 'var(--color-status-waiting)'
      : 'var(--color-status-running)';
  }
}

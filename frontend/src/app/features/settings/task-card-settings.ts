import { Component, inject } from '@angular/core';
import {
  TASK_CARD_ITEMS,
  TaskCardItemsStore,
  type TaskCardItem,
} from '@features/tasks/task-card-items-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { TaskCardPreview } from './task-card-preview';

/** What the cards of the tasks show in the sidebar. */
@Component({
  selector: 'app-task-card-settings',
  imports: [TaskCardPreview, TranslatePipe],
  template: `
    <h3 class="card-title">{{ 'Task cards' | t }}</h3>
    <div class="card">
      <app-task-card-preview class="preview" />
      @for (item of options; track item.identifier) {
        <label class="row">
          <span class="row-text">
            <span class="row-label">{{ item.label | t }}</span>
            <span class="row-hint">{{ item.hint | t }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [checked]="items.isShown(item.identifier)"
            [disabled]="dependsOnHidden(item.identifier)"
            (change)="items.toggle(item.identifier)"
          />
        </label>
      }
    </div>
  `,
  styleUrl: './settings-card.css',
  styles: `
    /* It stays in sight while the rows under it scroll. */
    .preview {
      position: sticky;
      top: 0;
      z-index: 1;
      border-bottom: 1px solid var(--color-border);
      border-radius: var(--radius-lg) var(--radius-lg) 0 0;
      background: var(--color-surface);
    }
  `,
})
export class TaskCardSettings {
  protected readonly items = inject(TaskCardItemsStore);
  protected readonly options = TASK_CARD_ITEMS;

  /** The status of every agent only shows along with the status. */
  protected dependsOnHidden(item: TaskCardItem): boolean {
    return item === 'everyAgent' && !this.items.isShown('status');
  }
}

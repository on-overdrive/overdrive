import { Component, computed, effect, inject, input } from '@angular/core';
import type { Task } from '@backend/domain';
import { TasksStore } from '@core/workspace/tasks-store';
import { LayoutTree } from '@features/layout/layout-tree';
import { LayoutsStore } from '@features/layout/layouts-store';
import { CreationProgress } from './creation-progress';
import { TaskHeader } from './task-header';

/** The selected task: its header and its terminal layout. */
@Component({
  selector: 'app-task-view',
  imports: [TaskHeader, CreationProgress, LayoutTree],
  template: `
    <app-task-header [task]="task()" />
    @if (progress(); as progress) {
      <app-creation-progress [progress]="progress" />
    }
    <div class="layout">
      @if (layout(); as root) {
        <app-layout-tree [task]="task()" [node]="root" />
      }
    </div>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-width: 0;
      min-height: 0;
      height: 100%;
    }
    .layout {
      display: flex;
      flex: 1;
      min-height: 0;
    }
  `,
})
export class TaskView {
  readonly task = input.required<Task>();
  private readonly layouts = inject(LayoutsStore);
  private readonly tasks = inject(TasksStore);

  protected readonly layout = computed(() => this.layouts.layouts()[this.task().id]);
  protected readonly progress = computed(() => {
    const progress = this.tasks.progress()[this.task().id];
    return progress && progress.step !== 'ready' ? progress : undefined;
  });

  constructor() {
    effect(() => void this.layouts.load(this.task().id));
  }
}

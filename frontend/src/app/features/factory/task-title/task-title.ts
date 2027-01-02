import {
  afterNextRender,
  Component,
  computed,
  ElementRef,
  inject,
  Injector,
  input,
  linkedSignal,
  viewChild,
} from '@angular/core';
import type { Task } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { Autofocus } from '@shared/autofocus';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * The title of a task, edited in place: Enter saves it, Escape gives up, and
 * leaving the field saves it too, unless it is empty.
 */
@Component({
  selector: 'app-task-title',
  imports: [Autofocus, Icon, TranslatePipe],
  templateUrl: './task-title.html',
  styleUrl: './task-title.css',
})
export class TaskTitle {
  private readonly tasks = inject(TasksStore);
  private readonly toasts = inject(ToastStore);
  private readonly injector = inject(Injector);

  readonly task = input.required<Task>();

  private readonly taskId = computed(() => this.task().id);
  /** Another task shows its title, whatever was being typed. */
  protected readonly editing = linkedSignal({ source: this.taskId, computation: () => false });
  protected readonly refused = linkedSignal({ source: this.editing, computation: () => false });
  private readonly shown = viewChild<ElementRef<HTMLElement>>('shown');

  edit(): void {
    this.editing.set(true);
  }

  protected press(event: KeyboardEvent, title: string): void {
    if (event.isComposing) {
      return;
    }
    if (event.key === 'Escape') {
      event.stopPropagation();
      this.close();
    } else if (event.key === 'Enter') {
      event.preventDefault();
      if (title.trim()) {
        this.close();
        void this.save(title);
      } else {
        this.refused.set(true);
      }
    }
  }

  protected leave(title: string): void {
    if (this.editing()) {
      this.editing.set(false);
      void this.save(title);
    }
  }

  /** Gives the keyboard back to the title. */
  private close(): void {
    this.editing.set(false);
    afterNextRender(() => this.shown()?.nativeElement.focus(), { injector: this.injector });
  }

  private async save(typed: string): Promise<void> {
    const title = typed.trim();
    const { id, title: previous } = this.task();
    if (!title || title === previous) {
      return;
    }
    try {
      await this.tasks.rename(id, title);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

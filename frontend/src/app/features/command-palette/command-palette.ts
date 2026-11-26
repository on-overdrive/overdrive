import { Component, computed, inject, signal } from '@angular/core';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { taskStatusLabel } from '@features/tasks/task-status-label';
import { filterEntries, type PaletteEntry } from './palette-entries';
import { PaletteResult } from './palette-result';

/** Jump to any task or run any command by typing a few letters. */
@Component({
  selector: 'app-command-palette',
  imports: [PaletteResult],
  templateUrl: './command-palette.html',
  styleUrl: './command-palette.css',
  host: { '(document:keydown.escape)': 'close()' },
})
export class CommandPalette {
  private readonly panels = inject(PanelsStore);
  private readonly commands = inject(CommandRegistry);
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  private readonly selection = inject(SelectionStore);

  protected readonly query = signal('');
  protected readonly activeIndex = signal(0);

  private readonly entries = computed<PaletteEntry[]>(() => [
    ...this.tasks.tasks().map((task) => ({
      identifier: `task:${task.id}`,
      title: task.title,
      detail: `${this.projects.find(task.projectId)?.name ?? ''} · ${task.branch} · ${taskStatusLabel(task.status)}`,
      group: 'Tasks',
      icon: 'branch' as const,
      run: () => this.selection.select(task.id),
    })),
    ...this.commands.available().map((command) => ({
      identifier: command.identifier,
      title: command.title,
      detail: command.group,
      group: command.group,
      icon: command.icon,
      shortcut: command.shortcut,
      run: command.run,
    })),
  ]);

  protected readonly results = computed(() => filterEntries(this.entries(), this.query()));

  protected search(query: string): void {
    this.query.set(query);
    this.activeIndex.set(0);
  }

  protected move(offset: number, event: Event): void {
    event.preventDefault();
    const count = this.results().length;
    if (count > 0) {
      this.activeIndex.set((this.activeIndex() + offset + count) % count);
    }
  }

  protected choose(index = this.activeIndex()): void {
    const entry = this.results()[index];
    this.close();
    entry?.run();
  }

  protected close(): void {
    this.panels.paletteOpen.set(false);
  }
}

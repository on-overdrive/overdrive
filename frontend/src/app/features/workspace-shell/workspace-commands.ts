import { inject, Injectable } from '@angular/core';
import { SplitDirection } from '@backend/domain';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { ThemeStore } from '@core/theme/theme-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { LayoutsStore } from '@features/layout/layouts-store';

/** Registers the commands of the whole window and their shortcuts. */
@Injectable({ providedIn: 'root' })
export class WorkspaceCommands {
  private readonly registry = inject(CommandRegistry);
  private readonly panels = inject(PanelsStore);
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  private readonly selection = inject(SelectionStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly themeStore = inject(ThemeStore);

  register(): void {
    const hasTask = () => this.tasks.selectedTask() !== undefined;
    const taskId = () => this.selection.taskId();
    const focusedPane = () => this.layouts.focusedPane()[taskId()] ?? '';

    this.registry.register(
      {
        identifier: 'palette.open',
        title: 'Open the command palette',
        group: 'General',
        icon: 'command',
        shortcut: 'Mod+K',
        run: () => this.panels.paletteOpen.set(true),
      },
      {
        identifier: 'settings.open',
        title: 'Open the settings',
        group: 'General',
        icon: 'settings',
        shortcut: 'Mod+,',
        run: () => this.panels.settingsOpen.set(true),
      },
      {
        identifier: 'appearance.cycle',
        title: 'Switch light, dark or system appearance',
        group: 'General',
        icon: 'sun',
        run: () => this.themeStore.cyclePreference(),
      },
      {
        identifier: 'task.new',
        title: 'New task',
        group: 'Tasks',
        icon: 'plus',
        shortcut: 'Mod+N',
        available: () => this.projects.projects().length > 0,
        run: () =>
          this.selection.openNewTask(
            this.tasks.selectedTask()?.projectId ?? this.projects.projects()[0].id,
          ),
      },
      {
        identifier: 'task.next',
        title: 'Next task',
        group: 'Tasks',
        shortcut: 'Mod+Shift+]',
        run: () => this.tasks.selectSibling(1),
      },
      {
        identifier: 'task.previous',
        title: 'Previous task',
        group: 'Tasks',
        shortcut: 'Mod+Shift+[',
        run: () => this.tasks.selectSibling(-1),
      },
      {
        identifier: 'task.resume',
        title: 'Resume the agent',
        group: 'Agent',
        icon: 'resume',
        available: hasTask,
        run: () => void this.tasks.resume(taskId()),
      },
      {
        identifier: 'task.stop',
        title: 'Stop the agent',
        group: 'Agent',
        icon: 'stop',
        available: hasTask,
        run: () => void this.tasks.stop(taskId()),
      },
      {
        identifier: 'pane.splitRight',
        title: 'Split the terminal right',
        group: 'Terminals',
        icon: 'splitRight',
        shortcut: 'Mod+D',
        available: hasTask,
        run: () =>
          this.layouts.split(taskId(), focusedPane(), SplitDirection.SplitDirectionHorizontal),
      },
      {
        identifier: 'pane.splitDown',
        title: 'Split the terminal down',
        group: 'Terminals',
        icon: 'splitDown',
        shortcut: 'Mod+Shift+D',
        available: hasTask,
        run: () =>
          this.layouts.split(taskId(), focusedPane(), SplitDirection.SplitDirectionVertical),
      },
      {
        identifier: 'pane.next',
        title: 'Focus the next terminal',
        group: 'Terminals',
        shortcut: 'Mod+]',
        available: hasTask,
        run: () => this.layouts.focusSibling(taskId(), 1),
      },
      {
        identifier: 'pane.previous',
        title: 'Focus the previous terminal',
        group: 'Terminals',
        shortcut: 'Mod+[',
        available: hasTask,
        run: () => this.layouts.focusSibling(taskId(), -1),
      },
      {
        identifier: 'panel.toggle',
        title: 'Toggle the side panel',
        group: 'Panels',
        icon: 'diff',
        shortcut: 'Mod+B',
        run: () => this.panels.toggleSidePanel(),
      },
      {
        identifier: 'panel.changes',
        title: 'Show the changes',
        group: 'Panels',
        icon: 'diff',
        shortcut: 'Mod+Shift+G',
        available: hasTask,
        run: () => this.panels.showSidePanel('changes'),
      },
      {
        identifier: 'panel.commit',
        title: 'Commit the staged changes',
        group: 'Panels',
        icon: 'check',
        available: hasTask,
        run: () => this.panels.showSidePanel('commit'),
      },
      {
        identifier: 'panel.context',
        title: 'Edit the task context',
        group: 'Panels',
        icon: 'context',
        available: hasTask,
        run: () => this.panels.showSidePanel('context'),
      },
      {
        identifier: 'panel.sessions',
        title: 'Show the agent sessions',
        group: 'Panels',
        icon: 'history',
        available: hasTask,
        run: () => this.panels.showSidePanel('sessions'),
      },
    );
  }
}

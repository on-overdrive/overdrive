import { Component, computed, effect, inject } from '@angular/core';
import { PanelsStore, type SidePanelTab } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { DiffPanel } from '@features/diff-viewer/diff-panel';
import { SessionHistory } from '@features/sessions/session-history';
import { HistoryPanel } from '@features/source-control/history-panel';
import { SourceControlPanel } from '@features/source-control/source-control-panel';
import { TabStrip, type TabDefinition } from '@shared/tab-strip';
import {
  PLUGIN_PANEL_TAB_PREFIX,
  PluginInterfaceStore,
} from '@core/plugins/plugin-interface-store';
import { PluginFrame } from '@features/plugins/plugin-frame';

/**
 * The right column: review, commit, history and sessions of the task, and the
 * panels of plugins.
 */
@Component({
  selector: 'app-side-panel',
  imports: [TabStrip, DiffPanel, SourceControlPanel, HistoryPanel, SessionHistory, PluginFrame],
  template: `
    <app-tab-strip
      [tabs]="tabs()"
      [selected]="panels.sidePanelTab()"
      (selectedChange)="select($event)"
    />
    <div class="content">
      @switch (panels.sidePanelTab()) {
        @case ('changes') {
          <app-diff-panel />
        }
        @case ('commit') {
          <app-source-control-panel />
        }
        @case ('graph') {
          <app-history-panel />
        }
        @case ('sessions') {
          <app-session-history />
        }
        @default {
          @if (pluginPanel(); as panel) {
            @for (source of [panel]; track source.key + source.url) {
              <app-plugin-frame class="plugin-panel" [source]="source" />
            }
          }
        }
      }
    </div>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-width: 0;
      overflow: hidden;
      min-height: 0;
      border-radius: var(--radius-lg);
      background: var(--color-background);
    }
    .content {
      flex: 1;
      min-height: 0;
    }
    .plugin-panel {
      height: 100%;
    }
  `,
})
export class SidePanel {
  protected readonly panels = inject(PanelsStore);
  private readonly changes = inject(WorktreeChangesStore);

  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  private readonly plugins = inject(PluginInterfaceStore);

  /** The plugin panel on screen, when the selected tab is one. */
  protected readonly pluginPanel = computed(() =>
    this.plugins.panels().find((panel) => panel.key === this.panels.sidePanelTab()),
  );

  /** Review, commit and history need git; a plain folder keeps the sessions. */
  private readonly gitRepository = computed(() => {
    const task = this.tasks.selectedTask();
    return task ? (this.projects.find(task.projectId)?.gitRepository ?? false) : false;
  });

  protected readonly tabs = computed<TabDefinition[]>(() => [
    ...(this.gitRepository()
      ? [
          {
            identifier: 'changes',
            label: 'Changes',
            icon: 'diff' as const,
            count: this.changes.againstBase().length,
          },
          {
            identifier: 'commit',
            label: 'Commit',
            icon: 'check' as const,
            count: this.changes.staged().length,
          },
          { identifier: 'graph', label: 'Graph', icon: 'branch' as const },
        ]
      : []),
    { identifier: 'sessions', label: 'Sessions', icon: 'history' },
    ...this.plugins.panels().map((panel) => ({
      identifier: panel.key,
      label: panel.title,
      icon: panel.icon ?? ('external' as const),
    })),
  ]);

  constructor() {
    effect(() => {
      const tab = this.panels.sidePanelTab();
      if (tab.startsWith(PLUGIN_PANEL_TAB_PREFIX)) {
        // A panel of a plugin disabled or denied since leaves its tab.
        if (!this.pluginPanel()) {
          this.panels.sidePanelTab.set(this.gitRepository() ? 'changes' : 'sessions');
        }
      } else if (!this.gitRepository() && tab !== 'sessions') {
        this.panels.sidePanelTab.set('sessions');
      }
    });
  }

  protected select(tab: string): void {
    this.panels.sidePanelTab.set(tab as SidePanelTab);
  }
}

import { Component, computed, effect, inject } from '@angular/core';
import { PanelsStore, type SidePanelTab } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { DiffPanel } from '@features/diff-viewer/diff-panel';
import { FileTreePanel } from '@features/file-tree/file-tree-panel';
import { ProjectSearchPanel } from '@features/project-search/project-search-panel';
import { SessionHistory } from '@features/sessions/session-history';
import { HistoryPanel } from '@features/source-control/history-panel';
import { SourceControlPanel } from '@features/source-control/source-control-panel';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { IconButton } from '@shared/icon-button';
import { TabStrip, type TabDefinition } from '@shared/tab-strip';
import { PluginInterfaceStore } from '@core/plugins/plugin-interface-store';
import { PluginFrame } from '@features/plugins/plugin-frame';
import { arrangeTabs } from './side-panel-tabs';
import { SidePanelTabsStore } from './side-panel-tabs-store';

/** Every tab of the panel, in its first order; the panels of plugins follow. */
const ALL_TABS = ['changes', 'commit', 'graph', 'sessions', 'search', 'files'];

/**
 * The right column: review, commit, history, sessions, search and files of the
 * task, and the panels of plugins.
 */
@Component({
  selector: 'app-side-panel',
  imports: [
    TabStrip,
    IconButton,
    DiffPanel,
    SourceControlPanel,
    HistoryPanel,
    SessionHistory,
    ProjectSearchPanel,
    FileTreePanel,
    PluginFrame,
  ],
  template: `
    <app-tab-strip
      [tabs]="tabs()"
      [selected]="panels.sidePanelTab()"
      [reorderable]="true"
      (selectedChange)="select($event)"
      (reordered)="arrangement.reorder($event, allTabs())"
      (menuRequested)="openMenu($event.event, $event.identifier, false)"
    >
      <app-icon-button
        icon="more"
        label="Arrange the tabs"
        (pressed)="openMenu($event, '', true)"
      />
    </app-tab-strip>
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
        @case ('search') {
          <app-project-search-panel />
        }
        @case ('files') {
          <app-file-tree-panel />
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

  /** Review, commit, history and files need git; a plain folder keeps the others. */
  private readonly gitRepository = computed(() => {
    const task = this.tasks.selectedTask();
    return task ? (this.projects.find(task.projectId)?.gitRepository ?? false) : false;
  });

  protected readonly arrangement = inject(SidePanelTabsStore);
  private readonly contextMenu = inject(ContextMenuStore);
  /** Every tab, the panels of the enabled plugins included. */
  protected readonly allTabs = computed(() => [
    ...ALL_TABS,
    ...this.plugins.panels().map((panel) => panel.key),
  ]);

  /** The tabs this task offers, before the user's arrangement. */
  private readonly availableTabs = computed<TabDefinition[]>(() => [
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
    { identifier: 'search', label: 'Search', icon: 'search' },
    ...(this.gitRepository()
      ? [{ identifier: 'files', label: 'Files', icon: 'folder' as const }]
      : []),
    ...this.plugins.panels().map((panel) => ({
      identifier: panel.key,
      label: panel.title,
      icon: panel.icon ?? ('external' as const),
    })),
  ]);

  protected readonly tabs = computed(() => {
    const available = this.availableTabs();
    return arrangeTabs(
      available.map((tab) => tab.identifier),
      this.arrangement.arrangement(),
    ).map((identifier) => available.find((tab) => tab.identifier === identifier)!);
  });

  constructor() {
    // A tab hidden, or that the task does not offer, gives way to the first one shown.
    effect(() => {
      const tab = this.panels.sidePanelTab();
      const shown = this.tabs();
      if (shown.length > 0 && !shown.some((candidate) => candidate.identifier === tab)) {
        this.panels.sidePanelTab.set(shown[0].identifier as SidePanelTab);
      }
    });
  }

  /**
   * The menu to show or hide each tab, and to move the one clicked, at the
   * pointer or under the button.
   */
  protected openMenu(event: MouseEvent, identifier: string, below: boolean): void {
    const shown = this.tabs().map((tab) => tab.identifier);
    const index = shown.indexOf(identifier);
    const moves: MenuItem[] =
      index < 0
        ? []
        : [
            {
              label: 'Move left',
              icon: 'chevronLeft',
              disabled: index === 0,
              run: () => this.arrangement.shift(identifier, -1, shown, this.allTabs()),
            },
            {
              label: 'Move right',
              icon: 'chevronRight',
              disabled: index === shown.length - 1,
              run: () => this.arrangement.shift(identifier, 1, shown, this.allTabs()),
            },
            {},
          ];
    const toggles: MenuItem[] = this.availableTabs().map((tab) => {
      const visible = shown.includes(tab.identifier);
      return {
        label: tab.label,
        icon: visible ? 'check' : undefined,
        // The last tab shown stays.
        disabled: visible && shown.length === 1,
        run: () => this.arrangement.toggleHidden(tab.identifier),
      };
    });
    const items = [
      ...moves,
      ...toggles,
      {},
      { label: 'Reset the tabs', run: () => this.arrangement.reset() },
    ];
    if (below) {
      this.contextMenu.openBelow(event, items);
    } else {
      this.contextMenu.openAt(event, items);
    }
  }

  protected select(tab: string): void {
    this.panels.sidePanelTab.set(tab as SidePanelTab);
  }
}

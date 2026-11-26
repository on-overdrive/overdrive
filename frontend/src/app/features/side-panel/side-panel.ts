import { Component, computed, inject } from '@angular/core';
import { PanelsStore, type SidePanelTab } from '@core/workspace/panels-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { ContextPanel } from '@features/context/context-panel';
import { DiffPanel } from '@features/diff-viewer/diff-panel';
import { SessionHistory } from '@features/sessions/session-history';
import { SourceControlPanel } from '@features/source-control/source-control-panel';
import { TabStrip, type TabDefinition } from '@shared/tab-strip';

/** The right column: review, commit, context and sessions of the task. */
@Component({
  selector: 'app-side-panel',
  imports: [TabStrip, DiffPanel, SourceControlPanel, ContextPanel, SessionHistory],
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
        @case ('context') {
          <app-context-panel />
        }
        @case ('sessions') {
          <app-session-history />
        }
      }
    </div>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-width: 0;
      min-height: 0;
      border-left: 1px solid var(--color-border);
      background: var(--color-background);
    }
    .content {
      flex: 1;
      min-height: 0;
    }
  `,
})
export class SidePanel {
  protected readonly panels = inject(PanelsStore);
  private readonly changes = inject(WorktreeChangesStore);

  protected readonly tabs = computed<TabDefinition[]>(() => [
    {
      identifier: 'changes',
      label: 'Changes',
      icon: 'diff',
      count: this.changes.againstBase().length,
    },
    { identifier: 'commit', label: 'Commit', icon: 'check', count: this.changes.staged().length },
    { identifier: 'context', label: 'Context', icon: 'context' },
    { identifier: 'sessions', label: 'Sessions', icon: 'history' },
  ]);

  protected select(tab: string): void {
    this.panels.sidePanelTab.set(tab as SidePanelTab);
  }
}

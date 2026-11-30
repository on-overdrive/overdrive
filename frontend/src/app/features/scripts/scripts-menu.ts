import { Injectable, inject } from '@angular/core';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { ScriptsStore } from '@core/scripts/scripts-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { GlobalRunsStore } from './global-runs-store';
import { ScriptRunner } from './script-runner';

/** The scripts menu of the title bar: every script, then their settings. */
@Injectable({ providedIn: 'root' })
export class ScriptsMenu {
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly scripts = inject(ScriptsStore);
  private readonly runner = inject(ScriptRunner);
  private readonly panels = inject(PanelsStore);
  private readonly globalRuns = inject(GlobalRunsStore);

  open(event: MouseEvent): void {
    const scripts: MenuItem[] = this.scripts.byRecentRun().map((script) => ({
      label: script.name,
      icon: 'play',
      hint:
        script.scope === 'global'
          ? 'global'
          : this.scripts.interpreter(script.interpreter)?.displayName,
      run: () => void this.runner.run(script),
    }));
    this.contextMenu.openBelow(event, [
      ...(scripts.length > 0 ? scripts : [{ label: 'No script yet', disabled: true }]),
      {},
      ...(this.globalRuns.visibleRuns().length > 0
        ? [
            {
              label: 'Show the scripts panel',
              icon: 'terminal' as const,
              run: () => this.globalRuns.open.set(true),
            },
          ]
        : []),
      { label: 'Manage scripts…', icon: 'edit', run: () => this.panels.openSettings('scripts') },
    ]);
  }
}

import { Component, computed, effect, inject, signal, untracked, viewChild } from '@angular/core';
import { Scope } from '@backend/features/scripts';
import { ScriptsStore } from '@core/scripts/scripts-store';
import { ToastStore } from '@core/notifications/toast-store';
import { onMacOS } from '@core/runtime/desktop-host';
import { EmptyState } from '@shared/empty-state/empty-state';
import { Icon } from '@shared/icon/icon';
import { GlobalRunsStore } from '@features/scripts/global-runs-store';
import { ScriptRepairStore } from '@features/scripts/script-repair-store';
import { AssistantPanel } from '../assistant-panel/assistant-panel';
import { ScriptEditor } from '../script-editor/script-editor';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The interpreter a new script starts with, by system. */
const DEFAULT_INTERPRETERS = ['zsh', 'bash', 'pwsh', 'windows-powershell'];

/** The global scripts: shortcuts to run anywhere, such as starting a project. */
@Component({
  selector: 'app-script-settings',
  imports: [TranslatePipe, AssistantPanel, EmptyState, Icon, ScriptEditor],
  templateUrl: './script-settings.html',
  styleUrls: ['../settings-section.css', '../settings-card.css', './script-settings.css'],
})
export class ScriptSettings {
  protected readonly store = inject(ScriptsStore);
  protected readonly globalRuns = inject(GlobalRunsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly selectedId = signal('');
  /** The terminal where the selected script failed, when the user asked to fix it. */
  protected readonly failedTerminalId = signal('');
  protected readonly selected = computed(() => {
    const scripts = this.store.scripts();
    return scripts.find((script) => script.id === this.selectedId()) ?? scripts[0];
  });

  protected readonly editor = viewChild(ScriptEditor);
  protected readonly interpreterName = computed(
    () => this.store.interpreter(this.selected()?.interpreter ?? '')?.displayName ?? '',
  );

  constructor() {
    const repairs = inject(ScriptRepairStore);
    effect(() => {
      if (repairs.pending()) {
        untracked(() => {
          const repair = repairs.take('script');
          if (repair) {
            this.selectedId.set(repair.scriptId);
            this.failedTerminalId.set(repair.terminalId);
          }
        });
      }
    });
  }

  protected select(scriptId: string): void {
    this.selectedId.set(scriptId);
    this.failedTerminalId.set('');
  }

  protected async create(): Promise<void> {
    const interpreters = this.store.interpreters();
    const preferred = onMacOS() ? DEFAULT_INTERPRETERS : DEFAULT_INTERPRETERS.slice(1);
    const interpreter =
      preferred.find((identifier) =>
        interpreters.some(
          (candidate) => candidate.identifier === identifier && candidate.available,
        ),
      ) ??
      interpreters.find((candidate) => candidate.available)?.identifier ??
      '';
    try {
      const script = await this.store.save({
        id: '',
        name: `Script ${this.store.scripts().length + 1}`,
        interpreter,
        scope: Scope.ScopeWorkspace,
        hideTerminal: false,
        workingDirectory: '',
        content: '',
        updatedAt: new Date().toISOString(),
        lastRunAt: null,
      });
      this.select(script.id);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

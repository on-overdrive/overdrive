import { Component, computed, inject, signal, viewChild } from '@angular/core';
import { Scope } from '@backend/features/scripts';
import { ScriptsStore } from '@core/scripts/scripts-store';
import { ToastStore } from '@core/notifications/toast-store';
import { onMacOS } from '@core/runtime/desktop-host';
import { EmptyState } from '@shared/empty-state';
import { Icon } from '@shared/icon';
import { GlobalRunsStore } from '@features/scripts/global-runs-store';
import { AssistantPanel } from './assistant-panel';
import { ScriptEditor } from './script-editor';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The interpreter a new script starts with, by system. */
const DEFAULT_INTERPRETERS = ['zsh', 'bash', 'pwsh', 'windows-powershell'];

/** The global scripts: shortcuts to run anywhere, such as starting a project. */
@Component({
  selector: 'app-script-settings',
  imports: [TranslatePipe, AssistantPanel, EmptyState, Icon, ScriptEditor],
  template: `
    <label class="toggle">
      <input
        type="checkbox"
        class="switch"
        [checked]="globalRuns.openOnStart()"
        (change)="globalRuns.setOpenOnStart($any($event.target).checked)"
      />
      <span>
        <span class="label">{{ 'Open the scripts panel when a script starts' | t }}</span>
      </span>
    </label>
    <div class="layout">
      <nav [attr.aria-label]="'Scripts' | t">
        @for (script of store.scripts(); track script.id) {
          <button
            type="button"
            [attr.aria-current]="script.id === selected()?.id ? 'true' : null"
            (click)="selectedId.set(script.id)"
          >
            {{ script.name }}
          </button>
        }
        <button type="button" class="new" (click)="create()">
          <app-icon name="plus" [size]="12" /> {{ 'New script' | t }}
        </button>
      </nav>
      @if (selected(); as script) {
        <div class="editing">
          <app-script-editor [script]="script" (deleted)="selectedId.set('')" />
          <!-- One assistant per script: an answer never lands in another. -->
          @for (id of [script.id]; track id) {
            <app-assistant-panel
              kind="script"
              [current]="editor()?.currentContent() ?? ''"
              [interpreter]="interpreterName()"
              (accepted)="editor()?.replaceContent($event)"
            />
          }
        </div>
      } @else {
        <app-empty-state
          icon="terminal"
          title="No script yet"
          description="Save the commands you run often, such as starting a project, and run them in one keystroke."
        />
      }
    </div>
  `,
  styleUrl: './settings-section.css',
  styles: `
    .toggle {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
    .toggle > span {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
    }
    .label {
      color: var(--color-text-strong);
      font-weight: 500;
    }
    .layout {
      display: grid;
      grid-template-columns: 150px minmax(0, 1fr);
      gap: var(--space-5);
      min-height: 400px;
    }
    .editing {
      display: flex;
      flex-direction: column;
      gap: var(--space-5);
      min-width: 0;
    }
    app-script-editor {
      flex: 1;
    }
    nav {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
      min-width: 0;
    }
    nav button {
      overflow: hidden;
      padding: var(--space-3) var(--space-4);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text-muted);
      text-align: left;
      text-overflow: ellipsis;
      white-space: nowrap;
      cursor: pointer;
    }
    nav button:hover {
      background: var(--color-hover);
    }
    nav button[aria-current='true'] {
      background: var(--color-selection);
      color: var(--color-text-strong);
    }
    .new {
      display: inline-flex;
      align-items: center;
      gap: var(--space-3);
    }
  `,
})
export class ScriptSettings {
  protected readonly store = inject(ScriptsStore);
  protected readonly globalRuns = inject(GlobalRunsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly selectedId = signal('');
  protected readonly selected = computed(() => {
    const scripts = this.store.scripts();
    return scripts.find((script) => script.id === this.selectedId()) ?? scripts[0];
  });

  protected readonly editor = viewChild(ScriptEditor);
  protected readonly interpreterName = computed(
    () => this.store.interpreter(this.selected()?.interpreter ?? '')?.displayName ?? '',
  );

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
      });
      this.selectedId.set(script.id);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

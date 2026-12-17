import { Component, inject, input, output } from '@angular/core';
import { Service as AgentsService, type ConfigurationFile } from '@backend/features/agents';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { ToastStore } from '@core/notifications/toast-store';
import { EditorsStore } from '@core/workspace/editors-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * The agent's own configuration files, such as CLAUDE.md and settings.json:
 * Overdrive does not edit them, it opens them in an editor.
 */
@Component({
  selector: 'app-agent-configuration-files',
  imports: [TranslatePipe],
  template: `
    <div class="heading">
      <span class="field-label">{{ 'Configuration of the user' | t }}</span>
      @if (agent() === 'claude-code') {
        <button type="button" class="button small" (click)="audit()">
          {{ 'Audit the Claude configuration' | t }}
        </button>
      }
    </div>
    <ul>
      @for (file of files(); track file.path) {
        <li>
          <span class="text">
            <span class="name">{{ file.name }}</span>
            <span class="description">{{ file.description | t }}</span>
            <span class="path" [title]="file.path">{{ file.path }}</span>
          </span>
          <button type="button" class="button small" (click)="chooseEditor($event, file)">
            {{ (file.exists ? 'Open in…' : 'Create in…') | t }}
          </button>
        </li>
      }
    </ul>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
    }
    .heading {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: var(--space-5);
    }
    .field-label {
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      font-weight: 500;
    }
    ul {
      display: flex;
      flex-direction: column;
      margin: 0;
      padding: 0;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      list-style: none;
    }
    li {
      display: flex;
      align-items: center;
      gap: var(--space-5);
      padding: var(--space-4) var(--space-5);
    }
    li + li {
      border-top: 1px solid var(--color-border);
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-1);
      min-width: 0;
    }
    .name {
      color: var(--color-text-strong);
      font-family: var(--font-mono);
      font-size: var(--text-sm);
    }
    .description {
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
    .path {
      overflow: hidden;
      color: var(--color-text-subtle);
      font-family: var(--font-mono);
      font-size: var(--text-xs);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .button {
      flex: none;
    }
  `,
})
export class AgentConfigurationFiles {
  readonly agent = input.required<string>();
  readonly files = input.required<ConfigurationFile[]>();
  /** A file was created to open it: the list tells it exists from now on. */
  readonly created = output<void>();

  private readonly editors = inject(EditorsStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  private readonly panels = inject(PanelsStore);
  private readonly workspaceActions = inject(WorkspaceActions);

  /** Runs /doctor prompt-audit in the folder of these files, then shows its tab. */
  protected audit(): void {
    const folder = this.files()[0].path.replace(/[\\/][^\\/]+$/, '');
    this.panels.settingsOpen.set(false);
    void this.workspaceActions.auditUserClaudeConfiguration(folder);
  }

  protected chooseEditor(event: MouseEvent, file: ConfigurationFile): void {
    const items: MenuItem[] = this.editors.editors().map((editor) => ({
      label: editor.name,
      icon: 'external',
      run: () => void this.open(file, (path) => this.editors.open(editor.identifier, path)),
    }));
    this.contextMenu.openBelow(event, [
      ...items,
      ...(items.length > 0 ? [{}] : []),
      {
        label: this.i18n.t('The default application'),
        icon: 'file',
        run: () => void this.open(file, (path) => this.editors.reveal(path)),
      },
    ]);
  }

  /** Creates the file when it is missing, then opens it. */
  private async open(
    file: ConfigurationFile,
    launch: (path: string) => Promise<void>,
  ): Promise<void> {
    try {
      const path = await AgentsService.PrepareConfigurationFile(this.agent(), file.path);
      await launch(path);
      if (!file.exists) {
        this.created.emit();
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

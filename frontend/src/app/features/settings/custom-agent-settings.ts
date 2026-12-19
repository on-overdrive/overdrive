import { Component, inject, signal } from '@angular/core';
import type { CustomAgentDefinition } from '@backend/domain';
import { Service as AgentsService } from '@backend/features/agents';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { AgentsStore } from '@core/workspace/agents-store';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { CustomAgentEditor } from './custom-agent-editor';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Declares command line agents without built-in support. */
@Component({
  selector: 'app-custom-agent-settings',
  imports: [TranslatePipe, Icon, IconButton, CustomAgentEditor],
  template: `
    <section>
      <h3 class="card-title">{{ 'Custom agents' | t }}</h3>
      <div class="card">
        @for (definition of definitions(); track definition.identifier; let index = $index) {
          @if (editingIndex() === index) {
            <div class="editor">
              <app-custom-agent-editor
                [definition]="definition"
                (saved)="save($event, index)"
                (cancelled)="editingIndex.set(-1)"
              />
            </div>
          } @else {
            <div class="row">
              <span class="tile" aria-hidden="true"><app-icon name="terminal" [size]="16" /></span>
              <span class="row-text">
                <span class="row-label">{{ definition.displayName }}</span>
                <span class="row-hint monospace command">{{ definition.command?.join(' ') }}</span>
              </span>
              <span class="tools">
                <app-icon-button icon="edit" label="Edit" (pressed)="editingIndex.set(index)" />
                <app-icon-button
                  icon="trash"
                  label="Remove"
                  tone="danger"
                  (pressed)="remove(index)"
                />
              </span>
            </div>
          }
        }
        @if (adding()) {
          <div class="editor">
            <app-custom-agent-editor (saved)="save($event, -1)" (cancelled)="adding.set(false)" />
          </div>
        } @else if (definitions().length === 0) {
          <!-- Without any, the card tells what they are for. -->
          <div class="row empty">
            <span class="tile" aria-hidden="true"><app-icon name="terminal" [size]="18" /></span>
            <span class="row-text">
              <span class="empty-title">{{
                'Any other command line agent, run in a terminal' | t
              }}</span>
              <span class="row-hint">{{
                'Give its command: each task runs it in its worktree, like the built-in agents.' | t
              }}</span>
            </span>
            <button type="button" class="button small primary" (click)="adding.set(true)">
              <app-icon name="plus" [size]="12" /> {{ 'Add a custom agent' | t }}
            </button>
          </div>
        } @else {
          <div class="row add">
            <span class="row-hint">{{
              'Any other command line agent, run in a terminal' | t
            }}</span>
            <button type="button" class="button small" (click)="adding.set(true)">
              <app-icon name="plus" [size]="12" /> {{ 'Add a custom agent' | t }}
            </button>
          </div>
        }
      </div>
    </section>
  `,
  styleUrl: './settings-card.css',
  styles: `
    .row {
      flex-wrap: nowrap;
      gap: var(--space-5);
    }
    /* An agent of its own shows as a terminal, in the place of the icon of
       a built-in agent. */
    .tile {
      display: inline-flex;
      flex: none;
      align-items: center;
      justify-content: center;
      width: 32px;
      height: 32px;
      border-radius: var(--radius-md);
      background: var(--color-hover);
      color: var(--color-text-muted);
    }
    .empty .tile {
      width: 40px;
      height: 40px;
      background: var(--color-accent-soft);
      color: var(--color-accent);
    }
    .empty {
      padding-block: var(--space-6);
    }
    .empty-title {
      color: var(--color-text-strong);
      font-weight: 500;
    }
    .command {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .tools {
      display: flex;
      flex: none;
      gap: var(--space-1);
    }
    .add {
      justify-content: space-between;
    }
    .button {
      display: inline-flex;
      flex: none;
      align-items: center;
      gap: var(--space-2);
    }
    .editor {
      padding: var(--space-5) var(--space-6);
    }
    .editor + .row,
    .row + .editor,
    .editor + .editor {
      border-top: 1px solid var(--color-border);
    }
  `,
})
export class CustomAgentSettings {
  private readonly agents = inject(AgentsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly definitions = signal<CustomAgentDefinition[]>([]);
  protected readonly editingIndex = signal(-1);
  protected readonly adding = signal(false);

  constructor() {
    if (inDesktopHost()) {
      void AgentsService.CustomAgents().then((definitions) =>
        this.definitions.set(definitions ?? []),
      );
    }
  }

  protected save(definition: CustomAgentDefinition, index: number): void {
    const next = [...this.definitions()];
    if (index >= 0) {
      next[index] = definition;
    } else {
      next.push(definition);
    }
    void this.persist(next);
  }

  protected remove(index: number): void {
    void this.persist(this.definitions().filter((_, position) => position !== index));
  }

  private async persist(definitions: CustomAgentDefinition[]): Promise<void> {
    try {
      await AgentsService.SaveCustomAgents(definitions);
      this.definitions.set(definitions);
      this.editingIndex.set(-1);
      this.adding.set(false);
      await this.agents.refresh();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

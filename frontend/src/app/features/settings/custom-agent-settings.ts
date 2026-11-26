import { Component, inject, signal } from '@angular/core';
import type { CustomAgentDefinition } from '@backend/domain';
import { Service as AgentsService } from '@backend/features/agents';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { AgentsStore } from '@core/workspace/agents-store';
import { IconButton } from '@shared/icon-button';
import { CustomAgentEditor } from './custom-agent-editor';

/** Declares command line agents without built-in support. */
@Component({
  selector: 'app-custom-agent-settings',
  imports: [IconButton, CustomAgentEditor],
  template: `
    <h3>Custom agents</h3>
    <p class="muted">
      Any command line agent runs in a terminal. Without hooks, its status comes from its output.
    </p>
    <ul>
      @for (definition of definitions(); track definition.identifier; let index = $index) {
        <li>
          @if (editingIndex() === index) {
            <app-custom-agent-editor
              [definition]="definition"
              (saved)="save($event, index)"
              (cancelled)="editingIndex.set(-1)"
            />
          } @else {
            <span class="name">{{ definition.displayName }}</span>
            <span class="command monospace">{{ definition.command?.join(' ') }}</span>
            <app-icon-button icon="edit" label="Edit" (pressed)="editingIndex.set(index)" />
            <app-icon-button icon="trash" label="Remove" tone="danger" (pressed)="remove(index)" />
          }
        </li>
      }
    </ul>
    @if (adding()) {
      <app-custom-agent-editor (saved)="save($event, -1)" (cancelled)="adding.set(false)" />
    } @else {
      <button type="button" class="button" (click)="adding.set(true)">Add a custom agent</button>
    }
  `,
  styleUrl: './settings-section.css',
  styles: `
    ul {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
      margin: 0;
      padding: 0;
      list-style: none;
    }
    li {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
    li:has(app-custom-agent-editor) {
      display: block;
    }
    .name {
      font-weight: 600;
    }
    .command {
      flex: 1;
      color: var(--color-text-muted);
    }
    button.button {
      align-self: flex-start;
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

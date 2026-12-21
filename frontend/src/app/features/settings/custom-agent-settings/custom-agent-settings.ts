import { Component, inject, signal } from '@angular/core';
import type { CustomAgentDefinition } from '@backend/domain';
import { Service as AgentsService } from '@backend/features/agents';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { AgentsStore } from '@core/workspace/agents-store';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { CustomAgentEditor } from '../custom-agent-editor/custom-agent-editor';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Declares command line agents without built-in support. */
@Component({
  selector: 'app-custom-agent-settings',
  imports: [TranslatePipe, Icon, IconButton, CustomAgentEditor],
  templateUrl: './custom-agent-settings.html',
  styleUrls: ['../settings-card.css', './custom-agent-settings.css'],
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

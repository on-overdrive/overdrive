import { Component, computed, inject } from '@angular/core';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';

/** Which agent new tasks start with: one chosen here, or the one used last. */
@Component({
  selector: 'app-default-agent-card',
  imports: [TranslatePipe, AgentIcon, SelectMenu],
  templateUrl: './default-agent-card.html',
  styleUrl: '../settings-card.css',
  styles: `
    :host {
      display: block;
    }
    .control {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
  `,
})
export class DefaultAgentCard {
  protected readonly agents = inject(AgentsStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  protected readonly options = computed<SelectMenuOption<string>[]>(() => [
    { value: '', label: this.i18n.t('Last used') },
    ...this.agents.providers().map((agent) => ({
      value: agent.identifier,
      label: !agent.installed
        ? `${agent.displayName} — ${this.i18n.t('not installed')}`
        : agent.disabled
          ? `${agent.displayName} — ${this.i18n.t('turned off')}`
          : agent.displayName,
      disabled: !agent.installed || agent.disabled,
    })),
  ]);

  protected async choose(identifier: string): Promise<void> {
    try {
      await this.agents.chooseDefault(identifier);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

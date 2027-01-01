import { Component, computed, inject } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import {
  WorkflowAssistantSettings,
  type AssistantMode,
} from '@features/factory/workflow-assistant-settings';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { EFFORT_LABELS } from '@shared/effort-labels';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { friendlyModelName } from '@shared/model-names';

const MODES: readonly { identifier: AssistantMode; label: string; description: string }[] = [
  { identifier: 'auto', label: 'Auto', description: 'Changes the workflow at once' },
  { identifier: 'plan', label: 'Plan', description: 'Proposes the change, for you to apply' },
];

/** The model, the effort and the mode of the agent asked to change a workflow. */
@Component({
  selector: 'app-factory-assistant-chips',
  imports: [AgentIcon, Icon, TranslatePipe],
  templateUrl: './factory-assistant-chips.html',
  styleUrl: '../../chat/chat-mode-chip/chat-mode-chip.css',
})
export class FactoryAssistantChips {
  protected readonly settings = inject(WorkflowAssistantSettings);
  private readonly menus = inject(ContextMenuStore);

  protected readonly modelName = computed(
    () =>
      friendlyModelName(this.settings.model() || this.settings.defaultModel()) || 'Default model',
  );
  protected readonly effortName = computed(() =>
    this.settings.effort() ? this.effortLabel(this.settings.effort()) : 'Default effort',
  );
  protected readonly modeName = computed(
    () => MODES.find((mode) => mode.identifier === this.settings.mode())?.label ?? '',
  );

  constructor() {
    if (inDesktopHost()) {
      const toasts = inject(ToastStore);
      this.settings.load().catch((error: unknown) => toasts.showFailure(error));
    }
  }

  protected openModels(event: MouseEvent): void {
    this.menus.openBelow(
      event,
      ['', ...this.settings.models()].map((model) => ({
        label: model ? friendlyModelName(model) : 'Default model',
        hint: model || friendlyModelName(this.settings.defaultModel()),
        icon: model === this.settings.model() ? 'check' : undefined,
        run: () => this.settings.chooseModel(model),
      })),
      { searchPlaceholder: 'Filter the models' },
    );
  }

  protected openEfforts(event: MouseEvent): void {
    this.menus.openBelow(
      event,
      ['', ...this.settings.efforts()].map((effort) => ({
        label: effort ? this.effortLabel(effort) : 'Default effort',
        icon: effort === this.settings.effort() ? 'check' : undefined,
        run: () => this.settings.chooseEffort(effort),
      })),
    );
  }

  protected openModes(event: MouseEvent): void {
    this.menus.openBelow(
      event,
      MODES.map((mode) => ({
        label: mode.label,
        hint: mode.description,
        icon: mode.identifier === this.settings.mode() ? 'check' : undefined,
        run: () => this.settings.chooseMode(mode.identifier),
      })),
    );
  }

  private effortLabel(effort: string): string {
    return EFFORT_LABELS[effort] ?? effort;
  }
}

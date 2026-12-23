import { inject, Injectable } from '@angular/core';
import { Service as WorkflowsService } from '@backend/features/workflows';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { PanelsStore } from './panels-store';

/** Whether the experiment of the factory is on, in the settings; off, it shows nowhere. */
@Injectable({ providedIn: 'root' })
export class FactoryExperiment {
  private readonly panels = inject(PanelsStore);
  private readonly toasts = inject(ToastStore);
  readonly enabled = this.panels.factoryEnabled.asReadonly();

  constructor() {
    void this.refresh();
  }

  private async refresh(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    try {
      this.panels.factoryEnabled.set(await WorkflowsService.Enabled());
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  async setEnabled(enabled: boolean): Promise<void> {
    await WorkflowsService.SetEnabled(enabled);
    if (!enabled) {
      this.panels.closeFactory();
    }
    this.panels.factoryEnabled.set(enabled);
  }
}

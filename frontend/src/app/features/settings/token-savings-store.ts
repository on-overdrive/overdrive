import { Injectable, inject, signal } from '@angular/core';
import {
  type OverdriveTool,
  Service as TasksService,
  type TokenSavings,
} from '@backend/features/tasks';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** The token savings, read once and saved at each change. */
@Injectable({ providedIn: 'root' })
export class TokenSavingsStore {
  private readonly toasts = inject(ToastStore);
  readonly savings = signal<TokenSavings | undefined>(undefined);
  readonly tools = signal<OverdriveTool[]>([]);

  load(): void {
    if (inDesktopHost()) {
      void TasksService.TokenSavings().then((savings) => this.savings.set(savings));
      void TasksService.OverdriveTools().then((tools) => this.tools.set(tools ?? []));
    }
  }

  async change(changes: Partial<TokenSavings>): Promise<void> {
    const previous = this.savings();
    if (!previous) {
      return;
    }
    const next = { ...previous, ...changes };
    this.savings.set(next);
    try {
      await TasksService.SetTokenSavings(next);
    } catch (error) {
      this.savings.set(previous);
      this.toasts.showFailure(error);
    }
  }
}

import { Component, computed, inject, signal } from '@angular/core';
import type { Listener } from '@backend/features/ports';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { readFailure } from '@core/runtime/failure';
import { PanelsStore } from '@core/workspace/panels-store';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { EmptyState } from '@shared/empty-state/empty-state';
import { IconButton } from '@shared/icon-button/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ListenerRow } from '../listener-row/listener-row';
import { PortsStore } from '../ports-store';

/** The processes listening on a port, to find the one holding a port and stop it. */
@Component({
  selector: 'app-ports-dialog',
  imports: [DialogFrame, EmptyState, IconButton, ListenerRow, TranslatePipe],
  templateUrl: './ports-dialog.html',
  styles: `
    .toolbar {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      margin-bottom: var(--space-3);
    }
    .toolbar input {
      flex: 1;
    }
  `,
})
export class PortsDialog {
  protected readonly store = inject(PortsStore);
  protected readonly panels = inject(PanelsStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  protected readonly filter = signal('');
  /** The process being stopped, whose button waits. */
  protected readonly stopping = signal<number | undefined>(undefined);

  /** Digits look for a port, anything else for a process name. */
  protected readonly visibleListeners = computed(() => {
    const filter = this.filter().trim().toLowerCase();
    if (!filter) {
      return this.store.listeners();
    }
    return this.store
      .listeners()
      .filter((listener) =>
        /^\d+$/.test(filter)
          ? String(listener.port).startsWith(filter) || String(listener.processId) === filter
          : listener.processName.toLowerCase().includes(filter),
      );
  });

  constructor() {
    void this.refresh();
  }

  protected async refresh(): Promise<void> {
    try {
      await this.store.refresh();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async stop(listener: Listener): Promise<void> {
    const name = listener.processName || String(listener.processId);
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Stop {name}?', { name }),
      message: this.i18n.t(
        'Process {id} listens on port {port}. It stops at once, without saving anything.',
        { id: listener.processId, port: listener.port },
      ),
      confirmLabel: 'Stop',
      tone: 'danger',
    });
    if (!confirmed) {
      return;
    }
    this.stopping.set(listener.processId);
    try {
      if (await this.stopOrElevate(listener, name)) {
        this.toasts.show(this.i18n.t('{name} stopped', { name }), 'success');
      }
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.stopping.set(undefined);
    }
  }

  /** Stops a process, as an administrator when it takes one and the user agrees. */
  private async stopOrElevate(listener: Listener, name: string): Promise<boolean> {
    try {
      await this.store.stop(listener);
      return true;
    } catch (error) {
      if (readFailure(error).kind !== 'needsAdministrator') {
        throw error;
      }
    }
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Stop {name} as an administrator?', { name }),
      message: this.i18n.t(
        'It runs with more rights than Overdrive, as a service or a program started as an administrator. Windows will ask you to allow it.',
      ),
      confirmLabel: 'Stop as administrator',
      tone: 'danger',
    });
    if (confirmed) {
      await this.store.stopAsAdministrator(listener);
    }
    return confirmed;
  }
}

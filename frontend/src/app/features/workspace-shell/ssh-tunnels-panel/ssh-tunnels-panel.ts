import { Component, inject, output } from '@angular/core';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { ToastStore } from '@core/notifications/toast-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { IconButton } from '@shared/icon-button/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The ports agents forwarded through SSH, above the status bar. */
@Component({
  selector: 'app-ssh-tunnels-panel',
  imports: [TranslatePipe, IconButton],
  host: { '(document:keydown.escape)': '$event.preventDefault(); closed.emit()' },
  templateUrl: './ssh-tunnels-panel.html',
  styleUrl: '../attention-panel.css',
  styles: `
    li {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      padding: var(--space-4);
    }
  `,
})
export class SSHTunnelsPanel {
  readonly closed = output<void>();
  protected readonly store = inject(SSHConnectionsStore);
  private readonly tasks = inject(TasksStore);
  private readonly toasts = inject(ToastStore);

  protected taskTitle(taskId: string): string {
    return this.tasks.tasks().find((task) => task.id === taskId)?.title ?? '';
  }

  protected async close(tunnelId: string): Promise<void> {
    try {
      await this.store.closeTunnel(tunnelId);
    } catch (error) {
      this.toasts.showFailure(error);
    }
    if (this.store.tunnels().length === 0) {
      this.closed.emit();
    }
  }
}

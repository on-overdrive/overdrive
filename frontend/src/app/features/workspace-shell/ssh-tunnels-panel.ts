import { Component, inject, output } from '@angular/core';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { ToastStore } from '@core/notifications/toast-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { IconButton } from '@shared/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The ports agents forwarded through SSH, above the status bar. */
@Component({
  selector: 'app-ssh-tunnels-panel',
  imports: [TranslatePipe, IconButton],
  host: { '(document:keydown.escape)': 'closed.emit()' },
  template: `
    <div class="backdrop" (click)="closed.emit()"></div>
    <section class="panel" role="dialog" [attr.aria-label]="'SSH tunnels' | t">
      <header>{{ 'SSH tunnels' | t }}</header>
      <ul>
        @for (tunnel of store.tunnels(); track tunnel.id) {
          <li>
            <span class="text">
              <span class="title monospace"
                >127.0.0.1:{{ tunnel.localPort }} → {{ tunnel.remoteHost }}:{{
                  tunnel.remotePort
                }}</span
              >
              <span class="details"
                >{{ tunnel.connectionName }} · {{ taskTitle(tunnel.taskId) }}</span
              >
            </span>
            <app-icon-button
              icon="close"
              label="Close the tunnel"
              [size]="14"
              (pressed)="close(tunnel.id)"
            />
          </li>
        }
      </ul>
    </section>
  `,
  styleUrl: './attention-panel.css',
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

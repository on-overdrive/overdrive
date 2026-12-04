import { Component, computed, inject, input } from '@angular/core';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { ToastStore } from '@core/notifications/toast-store';
import { IconButton } from '@shared/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Where agents may use a connection without asking, each revocable. */
@Component({
  selector: 'app-ssh-grant-list',
  imports: [TranslatePipe, IconButton],
  template: `
    <h4 class="card-title">{{ 'Allowed without asking' | t }}</h4>
    <div class="card">
      @for (grant of grants(); track grant.id) {
        <div class="row">
          <span class="row-text">
            <span class="row-label">{{ grant.subject }}</span>
            <span class="row-hint">{{
              (grant.taskId ? 'Task' : 'Every task of the project') | t
            }}</span>
          </span>
          <app-icon-button
            icon="close"
            label="Ask again"
            [size]="14"
            (pressed)="revoke(grant.id)"
          />
        </div>
      } @empty {
        <p class="row row-hint">{{ 'Agents ask before each use.' | t }}</p>
      }
    </div>
  `,
  styleUrls: ['./settings-card.css'],
  styles: `
    :host {
      display: block;
    }
    h4 {
      margin-top: var(--space-6);
    }
    p {
      margin: 0;
    }
  `,
})
export class SSHGrantList {
  readonly connectionId = input.required<string>();
  private readonly store = inject(SSHConnectionsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly grants = computed(() =>
    this.store.grants().filter((grant) => grant.connectionId === this.connectionId()),
  );

  protected async revoke(grantId: string): Promise<void> {
    try {
      await this.store.revoke(grantId);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

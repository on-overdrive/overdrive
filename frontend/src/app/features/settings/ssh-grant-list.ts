import { Component, computed, inject, input } from '@angular/core';
import type { Bot } from '@backend/features/bots';
import type { Grant } from '@backend/features/sshconnections';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { ToastStore } from '@core/notifications/toast-store';
import { BotsStore } from '@core/workspace/bots-store';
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
            <span class="row-label">{{ grant.bot?.name ?? grant.subject }}</span>
            <span class="row-hint">{{
              (grant.bot
                ? 'Every conversation of the bot'
                : grant.taskId
                  ? 'Task'
                  : 'Every task of the project'
              ) | t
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
        <p class="row row-hint">{{ 'Agents ask before each use' | t }}</p>
      }
    </div>
  `,
  styleUrls: ['./settings-card.css'],
  styles: `
    :host {
      display: block;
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
  private readonly bots = inject(BotsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly grants = computed(() =>
    this.store
      .grants()
      .filter((grant) => grant.connectionId === this.connectionId())
      .map((grant) => ({ ...grant, bot: this.botOf(grant) })),
  );

  /** The bot a grant is for: it works in a hidden project named after its identifier. */
  private botOf(grant: Grant): Bot | undefined {
    return this.bots
      .bots()
      .find((bot) =>
        grant.taskId ? bot.taskId === grant.taskId : bot.projectId === grant.projectId,
      );
  }

  protected async revoke(grantId: string): Promise<void> {
    try {
      await this.store.revoke(grantId);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

import { Component, computed, inject, signal } from '@angular/core';
import { Decision } from '@backend/features/plugins';
import { describePermission } from '@core/plugins/permission-descriptions';
import { PluginPermissionsStore } from '@core/plugins/plugin-permissions-store';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * The oldest call of plugin code waiting for the user, with what it does, and
 * the answers: deny, allow once, always allow. The plugin waits until the user
 * answers.
 */
@Component({
  selector: 'app-plugin-permission-prompt',
  imports: [TranslatePipe, Icon],
  templateUrl: './plugin-permission-prompt.html',
  styleUrl: './plugin-permission-prompt.css',
})
export class PluginPermissionPrompt {
  private readonly store = inject(PluginPermissionsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly deny = Decision.DecisionDeny;
  protected readonly once = Decision.DecisionOnce;
  protected readonly always = Decision.DecisionAlways;
  protected readonly busy = signal(false);
  protected readonly request = computed(() => this.store.requests()[0]);
  protected readonly count = computed(() => this.store.requests().length);
  protected readonly permission = computed(() =>
    describePermission(this.request()?.permission ?? ''),
  );

  protected async decide(decision: Decision): Promise<void> {
    const request = this.request();
    if (!request) {
      return;
    }
    this.busy.set(true);
    try {
      await this.store.decide(request.id, decision);
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.busy.set(false);
    }
  }
}

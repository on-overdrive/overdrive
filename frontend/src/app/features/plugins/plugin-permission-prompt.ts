import { Component, computed, inject, signal } from '@angular/core';
import { Decision } from '@backend/features/plugins';
import { describePermission } from '@core/plugins/permission-descriptions';
import { PluginPermissionsStore } from '@core/plugins/plugin-permissions-store';
import { ToastStore } from '@core/notifications/toast-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * The oldest call of plugin code waiting for the user, with what it does, and
 * the answers: deny, allow once, always allow. The plugin waits until the user
 * answers.
 */
@Component({
  selector: 'app-plugin-permission-prompt',
  imports: [TranslatePipe, Icon],
  template: `
    @if (request(); as request) {
      <section
        class="prompt"
        role="alertdialog"
        [attr.aria-label]="'Plugin permission request' | t"
      >
        <header>
          <app-icon name="settings" [size]="14" />
          <span>{{ 'Plugin permission' | t }}</span>
          @if (count() > 1) {
            <span class="count">{{ '1 of {count}' | t: { count: count() } }}</span>
          }
        </header>
        <p class="question">
          <strong>{{ request.pluginName }}</strong>
          {{ 'asks for this permission:' | t }}
          <strong class="permission">{{ permission().title | t: permission().parameters }}</strong>
        </p>
        <p class="description">{{ permission().description | t: permission().parameters }}</p>
        @if (request.detail) {
          <pre class="detail monospace">{{ request.detail }}</pre>
        }
        <div class="answers">
          <button
            type="button"
            class="button small ghost"
            [disabled]="busy()"
            (click)="decide(deny)"
          >
            {{ 'Deny' | t }}
          </button>
          <span class="spacer"></span>
          <button type="button" class="button small" [disabled]="busy()" (click)="decide(always)">
            {{ 'Always allow' | t }}
          </button>
          <button
            type="button"
            class="button small primary"
            [disabled]="busy()"
            (click)="decide(once)"
          >
            {{ 'Allow once' | t }}
          </button>
        </div>
      </section>
    }
  `,
  styles: `
    .prompt {
      position: fixed;
      right: var(--space-6);
      bottom: calc(var(--status-bar-height) + var(--space-3));
      z-index: 112;
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
      width: 460px;
      max-width: calc(100vw - 2 * var(--space-6));
      padding: var(--space-5);
      border: 1px solid var(--color-border-strong);
      border-radius: var(--radius-lg);
      background: var(--color-surface-raised);
      box-shadow: var(--shadow-overlay);
    }
    header {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 600;
      letter-spacing: 0.06em;
      text-transform: uppercase;
    }
    .count {
      margin-left: auto;
      font-weight: 400;
      letter-spacing: normal;
      text-transform: none;
    }
    p {
      margin: 0;
      line-height: 1.5;
    }
    .question {
      color: var(--color-text);
    }
    strong {
      color: var(--color-text-strong);
    }
    .permission {
      display: block;
    }
    .description {
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
    .detail {
      max-height: 160px;
      margin: 0;
      overflow: auto;
      padding: var(--space-3) var(--space-4);
      border-radius: var(--radius-md);
      background: var(--color-surface);
      color: var(--color-text-strong);
      font-size: var(--text-sm);
      white-space: pre-wrap;
      word-break: break-all;
    }
    .answers {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-3);
    }
    .spacer {
      flex: 1;
    }
  `,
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

import { Component, computed, inject, input, signal } from '@angular/core';
import { McpServersStore, type McpServer } from '@core/workspace/mcp-servers-store';
import { ToastStore } from '@core/notifications/toast-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { timeSince } from '@shared/time-since';
import { checkedJustNow } from '../server-text';

/** The tools a server offered when last tested, with a button to test it again. */
@Component({
  selector: 'app-mcp-server-tools',
  imports: [TranslatePipe, Icon],
  templateUrl: './mcp-server-tools.html',
  styleUrls: ['../mcp-card.css', './mcp-server-tools.css'],
})
export class McpServerTools {
  readonly server = input.required<McpServer>();

  private readonly store = inject(McpServersStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  protected readonly testing = signal(false);

  protected readonly summary = computed(() => {
    const check = this.server().check;
    if (!check) {
      return this.i18n.t('Not tested yet');
    }
    if (check.error) {
      return this.i18n.t('The connection failed');
    }
    const count = check.tools.length;
    const tools = this.i18n.t(count === 1 ? '1 tool' : '{count} tools', { count });
    const when = checkedJustNow(check.checkedAt)
      ? this.i18n.t('checked just now')
      : this.i18n.t('checked {when}', {
          when: timeSince(check.checkedAt, this.i18n.language()),
        });
    return `${tools} · ${when}`;
  });

  protected async test(): Promise<void> {
    this.testing.set(true);
    try {
      await this.store.test(this.server().id);
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.testing.set(false);
    }
  }
}

import { Injectable, computed, inject, signal } from '@angular/core';
import { capabilitiesOf, draftWith, type BotCapabilities } from '@core/workspace/bot-capabilities';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { BotsStore } from '@core/workspace/bots-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { faceOf, randomFace, type BotFace } from '@shared/bot-avatar-parts';

/**
 * What the user changes on the screen of a bot, kept apart from the bot until
 * saved: its sections share it, and one Save bar applies it all.
 */
@Injectable()
export class BotSettingsDraft {
  private readonly bots = inject(BotsStore);
  private readonly selection = inject(SelectionStore);
  private readonly agents = inject(AgentsStore);
  private readonly toasts = inject(ToastStore);

  /** The bot being changed; none for a new one. */
  readonly bot = computed(() => this.bots.find(this.selection.botIdForEditing() ?? ''));
  readonly name = signal(this.bot()?.name ?? '');
  readonly agent = signal(this.bot()?.providerIdentifier || this.agents.defaultProvider());
  readonly face = signal<BotFace>(
    this.bot() ? faceOf(this.bot()!.avatar, this.bot()!.name) : randomFace(),
  );
  readonly capabilities = signal<BotCapabilities>(capabilitiesOf(this.bot()));
  readonly saving = signal(false);

  readonly valid = computed(() => this.name().trim() !== '' && this.agent() !== '');
  readonly dirty = computed(() => {
    const bot = this.bot();
    if (!bot) {
      return true;
    }
    return (
      this.name().trim() !== bot.name ||
      this.agent() !== bot.providerIdentifier ||
      JSON.stringify(this.face()) !== JSON.stringify(faceOf(bot.avatar, bot.name)) ||
      JSON.stringify(this.capabilities()) !== JSON.stringify(capabilitiesOf(bot))
    );
  });

  change(changes: Partial<BotCapabilities>): void {
    this.capabilities.update((capabilities) => ({ ...capabilities, ...changes }));
  }

  /** Saves the bot and what it is given; false when it failed. */
  async save(): Promise<boolean> {
    this.saving.set(true);
    const draft = draftWith(
      { name: this.name().trim(), providerIdentifier: this.agent(), avatar: this.face() },
      this.capabilities(),
    );
    try {
      const bot = this.bot();
      const saved = bot ? await this.bots.update(bot.id, draft) : await this.bots.create(draft);
      if (!bot) {
        this.selection.selectBot(saved.id);
      }
      return true;
    } catch (error) {
      this.toasts.showFailure(error);
      return false;
    } finally {
      this.saving.set(false);
    }
  }
}

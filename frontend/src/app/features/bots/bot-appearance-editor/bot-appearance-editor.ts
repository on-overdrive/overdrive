import { Component, computed, inject, input, model } from '@angular/core';
import { BotAvatar } from '@shared/bot-avatar/bot-avatar';
import {
  BOT_COLORS,
  BOT_MOTIONS,
  BOT_PARTS,
  BOT_TEMPERAMENTS,
  randomFace,
  type BotFace,
} from '@shared/bot-avatar-parts';
import { Icon } from '@shared/icon/icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';

/**
 * Chooses the face of a bot: its look at rest and at work on top, then its
 * temperament and each part with its choices drawn on the bot itself.
 */
@Component({
  selector: 'app-bot-appearance-editor',
  imports: [BotAvatar, Icon, SelectMenu, TranslatePipe],
  templateUrl: './bot-appearance-editor.html',
  styleUrl: './bot-appearance-editor.css',
})
export class BotAppearanceEditor {
  readonly face = model.required<BotFace>();
  readonly name = input.required<string>();

  private readonly i18n = inject(I18nStore);
  protected readonly temperaments = BOT_TEMPERAMENTS;
  protected readonly parts = BOT_PARTS;
  protected readonly colors = BOT_COLORS;
  protected readonly randomFace = randomFace;
  protected readonly motionOptions = computed<SelectMenuOption<string>[]>(() =>
    BOT_MOTIONS.map((motion) => ({ value: motion.value, label: this.i18n.t(motion.label) })),
  );

  protected choose(key: keyof BotFace, choice: string): void {
    this.face.set(this.faceWith(key, choice));
  }

  /** The face with another choice for one part. */
  protected faceWith(key: keyof BotFace, choice: string): BotFace {
    return { ...this.face(), [key]: choice };
  }
}

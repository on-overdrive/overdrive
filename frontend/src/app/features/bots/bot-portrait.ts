import { Component, computed, effect, inject, input } from '@angular/core';
import type { Bot } from '@backend/features/bots';
import { BotsStore } from '@core/workspace/bots-store';
import { BotAvatar } from '@shared/bot-avatar/bot-avatar';
import type { BotMood } from '@shared/bot-avatar-parts';

/**
 * What shows for a bot: the image the user gave it, round-cropped like the
 * faces, else its drawn face.
 */
@Component({
  selector: 'app-bot-portrait',
  imports: [BotAvatar],
  host: { '[style.width.px]': 'size()', '[style.height.px]': 'size()' },
  template: `
    @if (image(); as source) {
      <img [src]="source" [alt]="bot().name" [style.width.px]="size()" [style.height.px]="size()" />
    } @else if (!bot().hasImage) {
      <app-bot-avatar [avatar]="bot().avatar" [name]="bot().name" [mood]="mood()" [size]="size()" />
    }
  `,
  styles: `
    :host {
      display: inline-flex;
      flex: none;
    }
    img {
      border-radius: 50%;
      object-fit: cover;
    }
  `,
})
export class BotPortrait {
  readonly bot = input.required<Bot>();
  readonly mood = input<BotMood>('idle');
  readonly size = input(32);

  private readonly store = inject(BotsStore);
  protected readonly image = computed(() =>
    this.bot().hasImage ? this.store.imageOf(this.bot().id) : '',
  );

  constructor() {
    effect(() => {
      const bot = this.bot();
      if (bot.hasImage) {
        void this.store.loadImage(bot.id);
      }
    });
  }
}

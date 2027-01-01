import { Component, computed, input } from '@angular/core';
import type { BotEyes, BotHeldPart } from '../bot-avatar-parts';
import { eyesOf, frameRadiusOf } from '../bot-expression';

/** Where a magnifying glass rests while the bot does not look through it. */
const LOWERED_LENS = { x: 54, y: 46, radius: 7 };
/** How far the lens reaches past the eye. */
const LENS_GAP = 0.6;

/** What a bot holds, with the hand that holds it. */
@Component({
  selector: 'svg:g[appBotHeld]',
  templateUrl: './bot-held.html',
  styleUrl: './bot-held.css',
})
export class BotHeld {
  readonly part = input.required<BotHeldPart>();
  readonly eyes = input.required<BotEyes>();
  /** Whether the magnifying glass is up to the eye. */
  readonly raised = input(false);
  /** The paint of the gloss laid over what it holds. */
  readonly gloss = input.required<string>();
  /** The color of the bot, for its hand. */
  readonly color = input.required<string>();

  /** Lighter than the body, for the hand to stand out on it. */
  protected readonly hand = computed(() => `color-mix(in srgb, ${this.color()} 55%, #ffffff)`);
  /** The lens is drawn as a circle of radius 1, scaled to its place. */
  protected readonly lensPlace = computed(() => {
    const eye = eyesOf(this.eyes(), true).at(-1)!;
    const lens = this.raised()
      ? { x: eye.x, y: eye.y, radius: frameRadiusOf(eye) + LENS_GAP }
      : LOWERED_LENS;
    return `translate(${lens.x} ${lens.y}) scale(${lens.radius})`;
  });
}

import { Component, computed, input } from '@angular/core';
import type { BotMotion } from '../bot-avatar-parts';

/** Where the dots of a thought sit, and when each lights up. */
const THOUGHT_DOTS = [
  { x: 49, delay: 0 },
  { x: 57, delay: 0.2 },
  { x: 65, delay: 0.4 },
];

/** What a bot holds or shows while it works: a laptop, its thoughts or a gear. */
@Component({
  selector: 'svg:g[appBotWorkProp]',
  templateUrl: './bot-work-prop.html',
  styleUrl: './bot-work-prop.css',
})
export class BotWorkProp {
  readonly motion = input.required<BotMotion>();
  /** The color of the bot, for its hands. */
  readonly color = input.required<string>();

  /** Lighter than the body, for the hands to stand out on it. */
  protected readonly hand = computed(() => `color-mix(in srgb, ${this.color()} 55%, #ffffff)`);
  protected readonly thoughtDots = THOUGHT_DOTS;
}

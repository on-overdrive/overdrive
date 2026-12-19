import { Component, computed, input } from '@angular/core';
import type { BotEyes, BotHeldPart } from './bot-avatar-parts';
import { eyesOf, frameRadiusOf } from './bot-expression';

/** Where a magnifying glass rests while the bot does not look through it. */
const LOWERED_LENS = { x: 54, y: 46, radius: 7 };
/** How far the lens reaches past the eye. */
const LENS_GAP = 0.6;

/** What a bot holds, with the hand that holds it. */
@Component({
  selector: 'svg:g[appBotHeld]',
  template: `
    @switch (part()) {
      @case ('magnifier') {
        <svg:g [attr.transform]="lensPlace()">
          <svg:path
            d="M0.7 0.7 L1.45 1.45"
            stroke="#8a5a34"
            stroke-width="0.4"
            stroke-linecap="round"
          />
          <svg:circle
            r="1"
            fill="#dff3ff"
            [attr.fill-opacity]="raised() ? 0.2 : 0.75"
            stroke="#59627d"
            stroke-width="0.24"
          />
          <svg:path
            d="M-0.62 -0.2 A0.65 0.65 0 0 1 -0.2 -0.62"
            fill="none"
            stroke="#ffffff"
            stroke-width="0.14"
            stroke-linecap="round"
          />
          <svg:circle class="hand" cx="1.3" cy="1.3" r="0.42" [style.fill]="hand()" />
        </svg:g>
      }
      @case ('mug') {
        <svg:path
          d="M60 46 h2 a3.5 3.5 0 0 1 0 8 h-2"
          fill="none"
          stroke="#e8ebf3"
          stroke-width="2"
        />
        <svg:path d="M48 43 H61 V54 A3 3 0 0 1 58 57 H51 A3 3 0 0 1 48 54 Z" fill="#f5f7fb" />
        <svg:path
          d="M48 43 H61 V54 A3 3 0 0 1 58 57 H51 A3 3 0 0 1 48 54 Z"
          [attr.fill]="gloss()"
        />
        <svg:path d="M50.5 48 V53" class="shine" />
        <svg:rect x="48" y="43" width="13" height="2.6" fill="#7a4b2a" />
        <svg:path
          d="M52 40 q-2 -2.5 0 -5 M57 40 q-2 -2.5 0 -5"
          fill="none"
          stroke="#aab1c5"
          stroke-width="1.4"
          stroke-linecap="round"
        />
        <svg:circle class="hand" cx="48.5" cy="51" r="4" [style.fill]="hand()" />
      }
      @case ('wrench') {
        <svg:g transform="rotate(24 54 50)">
          <svg:path
            d="M51.8 58 V42.5 A6 6 0 0 1 50.5 32.5 V37.5 L54 39.5 L57.5 37.5 V32.5 A6 6 0 0 1 56.2 42.5 V58 A2.2 2.2 0 0 1 51.8 58 Z"
            fill="#aeb7c9"
            stroke="#59627d"
            stroke-width="1"
            stroke-linejoin="round"
          />
          <svg:path
            d="M51.8 58 V42.5 A6 6 0 0 1 50.5 32.5 V37.5 L54 39.5 L57.5 37.5 V32.5 A6 6 0 0 1 56.2 42.5 V58 A2.2 2.2 0 0 1 51.8 58 Z"
            [attr.fill]="gloss()"
          />
          <svg:path d="M53 44 V54" class="shine" />
        </svg:g>
        <svg:circle class="hand" cx="53" cy="52" r="4.2" [style.fill]="hand()" />
      }
    }
  `,
  styles: `
    .shine {
      fill: none;
      stroke: #ffffff;
      stroke-opacity: 0.6;
      stroke-width: 1.2;
      stroke-linecap: round;
    }
    .hand {
      stroke: rgba(0, 0, 0, 0.35);
      stroke-width: 1px;
      vector-effect: non-scaling-stroke;
    }
  `,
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

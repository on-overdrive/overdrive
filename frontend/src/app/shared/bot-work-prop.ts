import { Component, computed, input } from '@angular/core';
import type { BotMotion } from './bot-avatar-parts';

/** Where the dots of a thought sit, and when each lights up. */
const THOUGHT_DOTS = [
  { x: 49, delay: 0 },
  { x: 57, delay: 0.2 },
  { x: 65, delay: 0.4 },
];

/** What a bot holds or shows while it works: a laptop, its thoughts or a gear. */
@Component({
  selector: 'svg:g[appBotWorkProp]',
  template: `
    @switch (motion()) {
      @case ('type') {
        <!-- The hands come first: they type behind the screen, seen from its back. -->
        <svg:circle class="hand" cx="22" cy="51.5" r="4.5" [style.fill]="hand()" />
        <svg:circle class="hand second" cx="42" cy="51.5" r="4.5" [style.fill]="hand()" />
        <svg:rect class="laptop" x="14" y="53" width="36" height="12" rx="2.5" />
        <svg:circle cx="32" cy="59" r="1.8" fill="#ffffff" opacity="0.7" />
      }
      @case ('think') {
        @for (dot of thoughtDots; track dot.x) {
          <svg:circle
            class="thought"
            [attr.cx]="dot.x"
            cy="5"
            r="3"
            [style.animation-delay.s]="dot.delay"
          />
        }
      }
      @case ('gear') {
        <svg:g class="gear">
          <svg:circle class="teeth" cx="53" cy="12" r="7" />
          <svg:circle class="wheel" cx="53" cy="12" r="4.5" />
        </svg:g>
      }
    }
  `,
  styles: `
    .laptop {
      fill: #3b4252;
      stroke: #7b869c;
      stroke-width: 1;
    }
    .hand {
      stroke: rgba(0, 0, 0, 0.45);
      stroke-width: 1;
      animation: tap 0.4s ease-in-out infinite;
    }
    .hand.second {
      animation-delay: -0.2s;
    }
    .thought {
      fill: var(--color-text-muted);
      animation: think 1.2s ease-in-out infinite both;
    }
    .teeth,
    .wheel {
      fill: none;
      stroke: var(--color-text-muted);
    }
    /* Eight teeth: the circumference, 2π × 7, in sixteen dashes. */
    .teeth {
      stroke-width: 3;
      stroke-dasharray: 2.749;
    }
    .wheel {
      stroke-width: 3;
    }
    .gear {
      transform-origin: 53px 12px;
      animation: turn 3s linear infinite;
    }
    @keyframes tap {
      50% {
        transform: translateY(-3px);
      }
    }
    @keyframes think {
      0%,
      60%,
      100% {
        opacity: 0.3;
      }
      30% {
        opacity: 1;
        transform: translateY(-2px);
      }
    }
    @keyframes turn {
      to {
        transform: rotate(360deg);
      }
    }
    @media (prefers-reduced-motion: reduce) {
      .hand,
      .thought,
      .gear {
        animation: none;
      }
    }
  `,
})
export class BotWorkProp {
  readonly motion = input.required<BotMotion>();
  /** The color of the bot, for its hands. */
  readonly color = input.required<string>();

  /** Lighter than the body, for the hands to stand out on it. */
  protected readonly hand = computed(() => `color-mix(in srgb, ${this.color()} 55%, #ffffff)`);
  protected readonly thoughtDots = THOUGHT_DOTS;
}

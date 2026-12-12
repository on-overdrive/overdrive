import { Component, computed, input } from '@angular/core';
import type { Avatar } from '@backend/features/bots';
import { faceOf, inkFor, type BotMood } from './bot-avatar-parts';
import { BotWorkProp } from './bot-work-prop';

/**
 * The little face of a bot, drawn from its parts. Its expression follows
 * what the bot does: the motion chosen for it at work, raised brows when it waits for an
 * answer, closed eyes asleep, crossed ones when it failed.
 */
@Component({
  selector: 'app-bot-avatar',
  imports: [BotWorkProp],
  host: {
    role: 'img',
    '[attr.aria-label]': 'name()',
    '[style.width.px]': 'size()',
    '[style.height.px]': 'size()',
  },
  template: `
    <svg viewBox="0 0 64 64" [class]="motionClass()" aria-hidden="true">
      <g class="figure">
        <g class="accessory">
          @switch (face().accessory) {
            @case ('antenna') {
              <line
                x1="32"
                y1="26"
                x2="32"
                y2="7"
                [attr.stroke]="ink()"
                stroke-width="2.5"
                stroke-linecap="round"
              />
              <circle class="tip" cx="32" cy="6" r="3.5" fill="#ffd166" />
            }
            @case ('horns') {
              <path d="M17 24 L12 8 L25 18 Z" [style.fill]="shade()" stroke-linejoin="round" />
              <path d="M47 24 L52 8 L39 18 Z" [style.fill]="shade()" stroke-linejoin="round" />
            }
            @case ('leaf') {
              <path
                d="M32 24 Q31 12 34 7"
                [style.stroke]="shade()"
                stroke-width="2"
                fill="none"
                stroke-linecap="round"
              />
              <path d="M34 8 Q42 2 47 8 Q40 13 34 8 Z" fill="#30a46c" />
            }
            @case ('headphones') {
              <path
                d="M9 36 Q9 9 32 9 Q55 9 55 36"
                fill="none"
                [style.stroke]="shade()"
                stroke-width="3.5"
                stroke-linecap="round"
              />
            }
          }
        </g>
        <g class="body" [attr.fill]="face().color" stroke="rgba(0, 0, 0, 0.12)" stroke-width="1.2">
          @switch (face().shape) {
            @case ('square') {
              <rect x="10" y="16" width="44" height="44" rx="12" />
            }
            @case ('drop') {
              <path d="M32 13 C42 23 54 31 54 43 A22 18 0 0 1 10 43 C10 31 22 23 32 13 Z" />
            }
            @case ('hexagon') {
              <path d="M32 14 L53 26 L53 50 L32 62 L11 50 L11 26 Z" stroke-linejoin="round" />
            }
            @case ('capsule') {
              <rect x="8" y="20" width="48" height="38" rx="19" />
            }
            @default {
              <circle cx="32" cy="38" r="22" />
            }
          }
        </g>
        <g class="details">
          <ellipse
            cx="23"
            cy="25"
            rx="8"
            ry="4"
            fill="#ffffff"
            opacity="0.28"
            transform="rotate(-24 23 25)"
          />
          @if (mood() !== 'error') {
            <ellipse cx="17.5" cy="44" rx="4" ry="2.4" fill="#ff5d8f" opacity="0.32" />
            <ellipse cx="46.5" cy="44" rx="4" ry="2.4" fill="#ff5d8f" opacity="0.32" />
          }
        </g>
        @if (face().accessory === 'beanie') {
          <path d="M12 26 Q14 8 32 8 Q50 8 52 26 Z" [style.fill]="shade()" />
          <rect x="10" y="23" width="44" height="6" rx="3" [attr.fill]="ink()" opacity="0.35" />
          <circle cx="32" cy="7" r="4" [style.fill]="shade()" />
        }
        @if (face().accessory === 'headphones') {
          <rect x="5" y="30" width="8" height="14" rx="4" [style.fill]="shade()" />
          <rect x="51" y="30" width="8" height="14" rx="4" [style.fill]="shade()" />
        }
        <g class="eyes" [attr.fill]="ink()" [attr.stroke]="ink()">
          @switch (eyes()) {
            @case ('closed') {
              <path
                d="M20 37 Q24 40 28 37 M36 37 Q40 40 44 37"
                fill="none"
                stroke-width="2.2"
                stroke-linecap="round"
              />
            }
            @case ('crossed') {
              <path
                d="M21 33 L27 39 M27 33 L21 39 M37 33 L43 39 M43 33 L37 39"
                stroke-width="2.2"
                stroke-linecap="round"
              />
            }
            @case ('ovals') {
              <ellipse cx="24" cy="36" rx="3" ry="4.5" stroke="none" />
              <ellipse cx="40" cy="36" rx="3" ry="4.5" stroke="none" />
              <circle cx="25" cy="34" r="1.2" fill="#ffffff" stroke="none" />
              <circle cx="41" cy="34" r="1.2" fill="#ffffff" stroke="none" />
            }
            @case ('visor') {
              <rect x="14" y="31" width="36" height="10" rx="5" stroke="none" />
              <circle cx="24" cy="36" r="2.4" [attr.fill]="face().color" stroke="none" />
              <circle cx="40" cy="36" r="2.4" [attr.fill]="face().color" stroke="none" />
            }
            @case ('cyclops') {
              <circle cx="32" cy="35" r="7.5" stroke="none" />
              <circle cx="32" cy="35" r="3" [attr.fill]="face().color" stroke="none" />
            }
            @case ('glasses') {
              <circle cx="24" cy="36" r="5.5" fill="none" stroke-width="2" />
              <circle cx="40" cy="36" r="5.5" fill="none" stroke-width="2" />
              <line x1="29.5" y1="36" x2="34.5" y2="36" stroke-width="2" />
              <circle cx="24" cy="36" r="2" stroke="none" />
              <circle cx="40" cy="36" r="2" stroke="none" />
            }
            @case ('sleepy') {
              <path
                d="M20 35 Q24 32 28 35 M36 35 Q40 32 44 35"
                fill="none"
                stroke-width="2.2"
                stroke-linecap="round"
              />
            }
            @default {
              <circle cx="24" cy="36" r="3.4" stroke="none" />
              <circle cx="40" cy="36" r="3.4" stroke="none" />
              <circle cx="25.1" cy="34.9" r="1.1" fill="#ffffff" stroke="none" />
              <circle cx="41.1" cy="34.9" r="1.1" fill="#ffffff" stroke="none" />
            }
          }
        </g>
        @if (mood() === 'waiting') {
          <path
            d="M20 28 L27 26 M37 26 L44 28"
            [attr.stroke]="ink()"
            stroke-width="2"
            stroke-linecap="round"
          />
        }
        <g class="mouth" [attr.fill]="ink()" [attr.stroke]="ink()">
          @switch (mouth()) {
            @case ('smile') {
              <path d="M26 46 Q32 51 38 46" fill="none" stroke-width="2.2" stroke-linecap="round" />
            }
            @case ('flat') {
              <line x1="27" y1="48" x2="37" y2="48" stroke-width="2.2" stroke-linecap="round" />
            }
            @case ('open') {
              <ellipse cx="32" cy="48" rx="3" ry="3.5" stroke="none" />
            }
            @case ('grin') {
              <path d="M24 45 H40 Q38 52 32 52 Q26 52 24 45 Z" stroke="none" />
            }
            @case ('wavy') {
              <path
                d="M25 48 Q27.3 45 29.6 48 T34.2 48 T38.8 48"
                fill="none"
                stroke-width="2"
                stroke-linecap="round"
              />
            }
          }
        </g>
      </g>
      @if (mood() === 'working') {
        <g appBotWorkProp [motion]="face().motion" [color]="face().color"></g>
      }
      @switch (mood()) {
        @case ('sleeping') {
          <text class="badge" x="49" y="16" font-size="11" font-weight="700">z</text>
        }
        @case ('waiting') {
          <text class="badge" x="49" y="16" font-size="12" font-weight="800">?</text>
        }
      }
    </svg>
  `,
  styles: `
    :host {
      display: inline-flex;
      flex: none;
    }
    svg {
      width: 100%;
      height: 100%;
      overflow: visible;
    }
    .badge {
      fill: var(--color-text-muted);
      font-family: inherit;
    }
    .motion-look .eyes {
      animation: scan 2.4s ease-in-out infinite;
    }
    .motion-type .eyes {
      animation: read 1.6s ease-in-out infinite;
    }
    .motion-think .eyes {
      transform: translate(1.5px, -2px);
    }
    .motion-hop .figure {
      transform-origin: 32px 60px;
      animation: hop 0.9s ease-in-out infinite;
    }
    .motion-dance .figure {
      transform-origin: 32px 60px;
      animation: dance 1.2s ease-in-out infinite;
    }
    .working:not(.motion-none) .tip {
      animation: blink 1s steps(2) infinite;
    }
    .sleeping .body {
      animation: breathe 3.2s ease-in-out infinite;
      transform-origin: 32px 60px;
    }
    .sleeping .badge {
      animation: float 2.4s ease-in-out infinite;
    }
    @keyframes scan {
      0%,
      100% {
        transform: translateX(0);
      }
      30% {
        transform: translateX(-2px);
      }
      70% {
        transform: translateX(2px);
      }
    }
    @keyframes read {
      0%,
      100% {
        transform: translate(-2px, 2px);
      }
      50% {
        transform: translate(2px, 2px);
      }
    }
    @keyframes hop {
      0%,
      100% {
        transform: scale(1.05, 0.92);
      }
      50% {
        transform: translateY(-6px);
      }
    }
    @keyframes dance {
      0%,
      100% {
        transform: rotate(-8deg);
      }
      25%,
      75% {
        transform: translateY(-2px);
      }
      50% {
        transform: rotate(8deg);
      }
    }
    @keyframes blink {
      50% {
        opacity: 0.25;
      }
    }
    @keyframes breathe {
      50% {
        transform: scaleY(0.97);
      }
    }
    @keyframes float {
      50% {
        transform: translateY(-2px);
      }
    }
    @media (prefers-reduced-motion: reduce) {
      .working .figure,
      .working .eyes,
      .working:not(.motion-none) .tip,
      .sleeping .body,
      .sleeping .badge {
        animation: none;
      }
    }
  `,
})
export class BotAvatar {
  readonly avatar = input<Partial<Avatar> | undefined>(undefined);
  /** The name of the bot: it fills the parts not chosen, and labels the face. */
  readonly name = input.required<string>();
  readonly mood = input<BotMood>('idle');
  readonly size = input(32);

  protected readonly face = computed(() => faceOf(this.avatar(), this.name()));
  /** The mood, and at work the motion chosen for the bot. */
  protected readonly motionClass = computed(() =>
    this.mood() === 'working' ? `working motion-${this.face().motion}` : this.mood(),
  );
  /** The color of the eyes and the mouth, readable on the body. */
  protected readonly ink = computed(() => inkFor(this.face().color));
  /** The color of the accessories, a darker shade of the body. */
  protected readonly shade = computed(
    () => `color-mix(in srgb, ${this.face().color} 60%, #111418)`,
  );
  protected readonly eyes = computed(() => {
    switch (this.mood()) {
      case 'sleeping':
        return 'closed';
      case 'error':
        return 'crossed';
      default:
        return this.face().eyes;
    }
  });
  protected readonly mouth = computed(() => {
    switch (this.mood()) {
      case 'sleeping':
        return 'flat';
      case 'error':
        return 'wavy';
      default:
        return this.face().mouth;
    }
  });
}

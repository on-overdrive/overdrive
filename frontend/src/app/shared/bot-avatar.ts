import { Component, computed, input } from '@angular/core';
import type { Avatar } from '@backend/features/bots';
import { faceOf, inkFor, type BotMood } from './bot-avatar-parts';
import { expressionOf } from './bot-expression';
import { BotEyes } from './bot-eyes';
import { BotEyewear } from './bot-eyewear';
import { BotHat } from './bot-hat';
import { BotHeld } from './bot-held';
import { BotMouth } from './bot-mouth';
import { BotWorkProp } from './bot-work-prop';

/**
 * The little face of a bot, drawn from its parts. Its temperament shows in its
 * lids, brows, gaze and posture, and its expression follows what it does: the
 * motion chosen for it at work, eyes on the user when it waits for an answer,
 * closed ones asleep, crossed ones when it failed.
 */
@Component({
  selector: 'app-bot-avatar',
  imports: [BotEyes, BotEyewear, BotHat, BotHeld, BotMouth, BotWorkProp],
  host: {
    role: 'img',
    '[attr.aria-label]': 'name()',
    '[style.width.px]': 'size()',
    '[style.height.px]': 'size()',
  },
  template: `
    <svg viewBox="0 0 64 64" [class]="motionClass()" aria-hidden="true">
      <g class="figure">
        <g [attr.transform]="tilt()">
          <g class="feet" [style.fill]="shade()">
            <ellipse cx="23" cy="60" rx="6" ry="3.6" />
            <ellipse cx="41" cy="60" rx="6" ry="3.6" />
          </g>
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
          <g
            class="body"
            [attr.fill]="face().color"
            stroke="rgba(0, 0, 0, 0.12)"
            stroke-width="1.2"
          >
            @switch (face().shape) {
              @case ('square') {
                <rect x="10" y="16" width="44" height="44" rx="12" />
              }
              @case ('drop') {
                <path d="M32 11 C37 19 55 23 55 42 A23 19 0 0 1 9 42 C9 23 27 19 32 11 Z" />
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
            @if (mood() !== 'error' && expression().blush > 0) {
              <g fill="#ff5d8f" [attr.opacity]="expression().blush">
                <ellipse cx="16.5" cy="46" rx="4.2" ry="2.6" />
                <ellipse cx="47.5" cy="46" rx="4.2" ry="2.6" />
              </g>
            }
          </g>
          <g appBotHat [hat]="face().accessory" [shade]="shade()" [ink]="ink()"></g>
          @if (face().accessory === 'headphones') {
            <rect x="5" y="30" width="8" height="14" rx="4" [style.fill]="shade()" />
            <rect x="51" y="30" width="8" height="14" rx="4" [style.fill]="shade()" />
          }
          <g
            appBotEyes
            class="eyes"
            [part]="face().eyes"
            [look]="eyes()"
            [expression]="expression()"
            [color]="face().color"
            [ink]="ink()"
            [magnified]="magnifying()"
            [framed]="face().eyewear !== 'none'"
          ></g>
          <g
            appBotEyewear
            [part]="face().eyewear"
            [eyes]="face().eyes"
            [magnified]="magnifying()"
          ></g>
          <g [attr.transform]="mouthTransform()">
            <g appBotMouth class="mouth" [part]="mouth()" [tongue]="tongue()" [ink]="ink()"></g>
          </g>
          @if (!handsBusy()) {
            <g
              appBotHeld
              [part]="face().held"
              [eyes]="face().eyes"
              [raised]="magnifying()"
              [color]="face().color"
            ></g>
          }
        </g>
      </g>
      @if (mood() === 'working') {
        <g appBotWorkProp [motion]="face().motion" [color]="face().color"></g>
      }
      @switch (mood()) {
        @case ('sleeping') {
          <text class="badge" x="57" y="14" font-size="11" font-weight="700">z</text>
        }
        @case ('waiting') {
          <text class="badge" x="57" y="14" font-size="12" font-weight="800">?</text>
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
    /* A gesture of its own, once, as the pointer reaches it: a bot at rest
       stays still, as it is always on screen. */
    :host(:hover) .idle .figure {
      transform-origin: 32px 60px;
      animation-duration: 0.9s;
      animation-timing-function: ease-in-out;
    }
    :host(:hover) .temperament-cheerful .figure {
      animation-name: bounce;
    }
    :host(:hover) .temperament-curious .figure {
      animation-name: peek;
    }
    :host(:hover) .temperament-grumpy .figure {
      animation-name: stomp;
    }
    :host(:hover) .temperament-smug .figure {
      animation-name: nod;
    }
    :host(:hover) .temperament-shy .figure {
      animation-name: hide;
    }
    :host(:hover) .temperament-dreamy .figure {
      animation-name: sway;
    }
    :host(:hover) .temperament-zany .figure {
      animation-name: wobble;
    }
    /* The deadpan one only blinks. */
    :host(:hover) .idle.temperament-deadpan .eyes {
      transform-origin: 32px 35px;
      animation: slow-blink 0.9s ease-in-out;
    }
    @keyframes bounce {
      25%,
      75% {
        transform: translateY(-6px);
      }
      50% {
        transform: scale(1.06, 0.9);
      }
    }
    @keyframes peek {
      40%,
      70% {
        transform: translate(3px, -2px) rotate(8deg);
      }
    }
    @keyframes stomp {
      20%,
      60% {
        transform: translateY(-3px) rotate(-3deg);
      }
      40%,
      80% {
        transform: scale(1.06, 0.92);
      }
    }
    @keyframes nod {
      50% {
        transform: rotate(-9deg) translateY(-1px);
      }
    }
    @keyframes hide {
      40%,
      70% {
        transform: scale(0.92, 0.78);
      }
    }
    @keyframes sway {
      30% {
        transform: rotate(5deg);
      }
      70% {
        transform: rotate(-5deg);
      }
    }
    @keyframes wobble {
      20% {
        transform: rotate(-16deg) scale(1.05);
      }
      50% {
        transform: rotate(16deg) translateY(-4px);
      }
      80% {
        transform: rotate(-8deg);
      }
    }
    @keyframes slow-blink {
      40%,
      60% {
        transform: scaleY(0.08);
      }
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
      .sleeping .badge,
      :host(:hover) .idle .figure,
      :host(:hover) .idle .eyes {
        animation: none !important;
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
  /** The mood, with the motion chosen for work or the temperament, whose gesture a hover plays. */
  protected readonly motionClass = computed(() =>
    this.mood() === 'working'
      ? `working motion-${this.face().motion}`
      : `${this.mood()} temperament-${this.face().temperament}`,
  );
  /** The color of the eyes and the mouth, readable on the body. */
  protected readonly ink = computed(() => inkFor(this.face().color));
  /** The color of the accessories, a darker shade of the body. */
  protected readonly shade = computed(
    () => `color-mix(in srgb, ${this.face().color} 60%, #111418)`,
  );
  protected readonly expression = computed(() =>
    expressionOf(this.face().temperament, this.mood()),
  );
  protected readonly tilt = computed(() => `rotate(${this.expression().tilt} 32 58)`);
  protected readonly eyes = computed(() => {
    switch (this.mood()) {
      case 'sleeping':
        return 'closed';
      case 'error':
        return 'crossed';
      default:
        return 'open';
    }
  });
  /** A bot looks through its magnifying glass whenever its eyes are open. */
  protected readonly magnifying = computed(
    () => this.face().held === 'magnifier' && this.eyes() === 'open' && !this.handsBusy(),
  );
  /** Both hands type: it puts down what it holds. */
  protected readonly handsBusy = computed(
    () => this.mood() === 'working' && this.face().motion === 'type',
  );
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
  /** The mouth of a mood is the same for every temperament. */
  protected readonly ownMouth = computed(() => this.eyes() === 'open');
  protected readonly mouthTransform = computed(() =>
    this.ownMouth() ? this.expression().mouth : '',
  );
  protected readonly tongue = computed(
    () => this.ownMouth() && this.expression().tongue && !['none', 'open'].includes(this.mouth()),
  );
}

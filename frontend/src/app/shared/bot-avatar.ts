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

let gradientCount = 0;

/** A hexagon with rounded corners, in the same space as the other shapes. */
const HEXAGON_PATH = roundedPolygon(
  [
    [32, 14],
    [53, 26],
    [53, 50],
    [32, 62],
    [11, 50],
    [11, 26],
  ],
  5,
);

function roundedPolygon(points: number[][], radius: number): string {
  const along = ([fromX, fromY]: number[], [toX, toY]: number[]): string => {
    const length = Math.hypot(toX - fromX, toY - fromY);
    const share = radius / length;
    return `${(fromX + (toX - fromX) * share).toFixed(2)} ${(fromY + (toY - fromY) * share).toFixed(2)}`;
  };
  return (
    points
      .map((point, position) => {
        const before = points[(position + points.length - 1) % points.length];
        const after = points[(position + 1) % points.length];
        return `${position === 0 ? 'M' : 'L'}${along(point, before)} Q${point[0]} ${point[1]} ${along(point, after)}`;
      })
      .join(' ') + ' Z'
  );
}

/** How long a blink cycle lasts, in seconds, to space the blinks of bots apart. */
const BLINK_CYCLE = 5.5;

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
      <defs>
        <radialGradient [attr.id]="gradientId" cx="0.34" cy="0.26" r="0.9">
          <stop offset="0" [style.stop-color]="tint()" />
          <stop offset="0.5" [style.stop-color]="face().color" />
          <stop offset="1" [style.stop-color]="deep()" />
        </radialGradient>
        <linearGradient [attr.id]="glossId" x1="0.1" y1="0" x2="0.5" y2="1">
          <stop offset="0" stop-color="#ffffff" stop-opacity="0.5" />
          <stop offset="0.5" stop-color="#ffffff" stop-opacity="0" />
          <stop offset="1" stop-color="#1b1038" stop-opacity="0.2" />
        </linearGradient>
      </defs>
      <ellipse class="ground" cx="32" cy="62" rx="19" ry="2.4" />
      <g class="figure">
        <g [attr.transform]="tilt()">
          <g class="feet" [style.fill]="deep()" [style.stroke]="rim()" stroke-width="1">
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
                <circle cx="30.8" cy="4.8" r="1.1" fill="#ffffff" opacity="0.8" />
              }
              @case ('horns') {
                <path d="M17 24 L12 8 L25 18 Z" [style.fill]="shade()" stroke-linejoin="round" />
                <path d="M47 24 L52 8 L39 18 Z" [style.fill]="shade()" stroke-linejoin="round" />
                <path d="M17 24 L12 8 L25 18 Z M47 24 L52 8 L39 18 Z" [attr.fill]="gloss()" />
                <path d="M15.5 17 L13.5 11 M44.5 17.5 L50.5 11" class="shine" />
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
                <path d="M34 8 Q42 2 47 8 Q40 13 34 8 Z" [attr.fill]="gloss()" />
                <path d="M37 7 Q41 4.8 44 6.5" class="shine" />
              }
              @case ('headphones') {
                <path
                  d="M9 36 Q9 9 32 9 Q55 9 55 36"
                  fill="none"
                  [style.stroke]="shade()"
                  stroke-width="3.5"
                  stroke-linecap="round"
                />
                <path d="M16 22 Q19 12 28 10.5" class="shine" />
              }
            }
          </g>
          <g
            class="body"
            [attr.fill]="'url(#' + gradientId + ')'"
            [style.stroke]="rim()"
            stroke-width="1.6"
            stroke-linejoin="round"
          >
            @switch (face().shape) {
              @case ('square') {
                <rect x="10" y="16" width="44" height="44" rx="17" />
              }
              @case ('drop') {
                <path
                  d="M28.5 13.5 Q32 8 35.5 13.5 C41 21 55 25 55 42 A23 19 0 0 1 9 42 C9 25 23 21 28.5 13.5 Z"
                />
              }
              @case ('hexagon') {
                <path [attr.d]="hexagonPath" />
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
              cx="22.5"
              cy="24.5"
              rx="9"
              ry="4.4"
              fill="#ffffff"
              opacity="0.5"
              transform="rotate(-28 22.5 24.5)"
            />
            <circle cx="33" cy="20.5" r="1.5" fill="#ffffff" opacity="0.6" />
            @if (mood() !== 'error' && expression().blush > 0) {
              <g fill="#ff5d8f" [attr.opacity]="expression().blush">
                <ellipse cx="16.5" cy="46" rx="4.2" ry="2.6" />
                <ellipse cx="47.5" cy="46" rx="4.2" ry="2.6" />
              </g>
            }
          </g>
          <g
            appBotHat
            [hat]="face().accessory"
            [shade]="shade()"
            [ink]="ink()"
            [gloss]="gloss()"
          ></g>
          @if (face().accessory === 'headphones') {
            <rect x="5" y="30" width="8" height="14" rx="4" [style.fill]="shade()" />
            <rect x="51" y="30" width="8" height="14" rx="4" [style.fill]="shade()" />
            <rect x="5" y="30" width="8" height="14" rx="4" [attr.fill]="gloss()" />
            <rect x="51" y="30" width="8" height="14" rx="4" [attr.fill]="gloss()" />
            <path d="M7.5 34 V38 M53.5 34 V38" class="shine" />
          }
          <g class="blink" [style.animation-delay.s]="blinkDelay()">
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
          </g>
          <g
            appBotEyewear
            [part]="face().eyewear"
            [eyes]="face().eyes"
            [magnified]="magnifying()"
            [gloss]="gloss()"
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
              [gloss]="gloss()"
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
    /* The small highlight of an accessory. */
    .shine {
      fill: none;
      stroke: #ffffff;
      stroke-opacity: 0.6;
      stroke-width: 1.3;
      stroke-linecap: round;
    }
    .badge {
      fill: var(--color-text-muted);
      font-family: inherit;
    }
    /* A soft shadow on the ground, which stays put when the bot hops. */
    .ground {
      fill: #000000;
      opacity: 0.16;
    }
    /* The bot blinks now and then, each at its own time. */
    .idle .blink,
    .waiting .blink,
    .working .blink {
      transform-origin: 32px 35px;
      animation: blink-eyes 5.5s ease-in-out infinite;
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
    @keyframes blink-eyes {
      0%,
      94%,
      100% {
        transform: scaleY(1);
      }
      97% {
        transform: scaleY(0.1);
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
      .blink,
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
  protected readonly gradientId = `bot-body-${gradientCount++}`;
  protected readonly hexagonPath = HEXAGON_PATH;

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
  /** The light of the jelly, near the highlight. */
  protected readonly tint = computed(() => `color-mix(in srgb, ${this.face().color} 50%, #ffffff)`);
  /** The deep side of the jelly, tinted with violet so that shades stay colorful. */
  protected readonly deep = computed(() => `color-mix(in srgb, ${this.face().color} 74%, #3b2b78)`);
  /** The darker rim around the body. */
  protected readonly rim = computed(() => `color-mix(in srgb, ${this.face().color} 62%, #2a1f5c)`);
  /** A soft light on top, shade below, laid over the accessories. */
  protected readonly glossId = `${this.gradientId}-gloss`;
  protected readonly gloss = computed(() => `url(#${this.glossId})`);
  protected readonly blinkDelay = computed(() => -((this.name().length * 1.37) % BLINK_CYCLE));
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

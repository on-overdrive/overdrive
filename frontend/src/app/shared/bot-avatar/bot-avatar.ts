import { Component, computed, input } from '@angular/core';
import type { Avatar } from '@backend/features/bots';
import {
  arePlain,
  faceOf,
  inkFor,
  isCreature,
  placementOf,
  type BotMood,
} from '../bot-avatar-parts';
import { expressionOf } from '../bot-expression';
import { BotBody } from '../bot-body/bot-body';
import { BotEyes } from '../bot-eyes/bot-eyes';
import { BotEyewear } from '../bot-eyewear/bot-eyewear';
import { BotHat } from '../bot-hat/bot-hat';
import { BotHeld } from '../bot-held/bot-held';
import { BotMouth } from '../bot-mouth/bot-mouth';
import { BotWorkProp } from '../bot-work-prop/bot-work-prop';

let gradientCount = 0;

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
  imports: [BotBody, BotEyes, BotEyewear, BotHat, BotHeld, BotMouth, BotWorkProp],
  host: {
    role: 'img',
    '[attr.aria-label]': 'name()',
    '[style.width.px]': 'size()',
    '[style.height.px]': 'size()',
  },
  templateUrl: './bot-avatar.html',
  styleUrl: './bot-avatar.css',
})
export class BotAvatar {
  protected readonly gradientId = `bot-body-${gradientCount++}`;

  readonly avatar = input<Partial<Avatar> | undefined>(undefined);
  /** The name of the bot: it fills the parts not chosen, and labels the face. */
  readonly name = input.required<string>();
  readonly mood = input<BotMood>('idle');
  readonly size = input(32);

  protected readonly face = computed(() => faceOf(this.avatar(), this.name()));
  protected readonly creature = computed(() => isCreature(this.face().shape));
  private readonly placement = computed(() => placementOf(this.face().shape));
  protected readonly facePlace = computed(() => `translate(0 ${this.placement().face})`);
  protected readonly headPlace = computed(() => `translate(0 ${this.placement().head})`);
  /** Plain eyes leave the face bare, and so does a failure. */
  protected readonly blush = computed(() =>
    this.mood() === 'error' || arePlain(this.face().eyes) ? 0 : this.expression().blush,
  );
  /** The mood, with the motion chosen for work or the temperament, whose gesture a hover plays. */
  protected readonly motionClass = computed(() =>
    this.mood() === 'working'
      ? `working motion-${this.face().motion}`
      : `${this.mood()} temperament-${this.face().temperament}`,
  );
  /** The color of the eyes and the mouth, readable on the body. */
  protected readonly ink = computed(() => inkFor(this.face().color));
  /** The light of the jelly, near the highlight. */
  protected readonly tint = computed(
    () => `color-mix(in srgb, ${this.face().color} ${this.creature() ? 86 : 50}%, #ffffff)`,
  );
  /** The deep side of the jelly, tinted with violet so that shades stay colorful. */
  protected readonly deep = computed(
    () => `color-mix(in srgb, ${this.face().color} ${this.creature() ? 90 : 74}%, #3b2b78)`,
  );
  /** The light edge of an egg. */
  protected readonly light = computed(
    () => `color-mix(in srgb, ${this.face().color} 55%, #ffffff)`,
  );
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

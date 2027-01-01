import { Component, computed, input } from '@angular/core';
import { arePlain, type BotEyes as EyesPart } from '../bot-avatar-parts';
import {
  eyesOf,
  frameRadiusOf,
  lidOf,
  plainEyeOf,
  type BotEye,
  type BotExpression,
} from '../bot-expression';

const PUPIL_COLOR = '#2b2d42';
/** Darker than the pupils, as nothing white sets plain eyes off the body. */
const PLAIN_COLOR = '#14151c';
const VISOR_COLOR = '#22263a';
/** The pupil next to the eye, and the shine next to the pupil. */
const PUPIL_SHARE = 0.56;
const SHINE_SHARE = 0.34;
/** Where the lids of sleepy eyes stop at most. */
const SLEEPY_LID = -0.05;
const BROW_GAP = 2.4;
const BROW_HALF_LENGTH = 5;
/** Above this, a brow leaves the lower bodies. */
const HIGHEST_BROW = 23.5;

/** The eyes of a bot: their lids, brows and gaze show its temperament. */
@Component({
  selector: 'svg:g[appBotEyes]',
  templateUrl: './bot-eyes.html',
  styles: `
    .line {
      stroke-width: 2.8;
      stroke-linecap: round;
    }
  `,
})
export class BotEyes {
  readonly part = input.required<EyesPart>();
  readonly look = input.required<'open' | 'closed' | 'crossed'>();
  readonly expression = input.required<BotExpression>();
  /** Whether the last eye looks through a magnifying glass. */
  readonly magnified = input(false);
  /** Whether the eyes wear something, which the brows stay above. */
  readonly framed = input(false);
  /** The color of the body. */
  readonly color = input.required<string>();
  /** The color of the lines, readable on the body. */
  readonly ink = input.required<string>();

  protected readonly pupilColor = PUPIL_COLOR;
  protected readonly visorColor = VISOR_COLOR;
  protected readonly plain = computed(() => arePlain(this.part()));
  /** Closed and crossed eyes are wider than plain ones, and need the room too. */
  private readonly spread = computed(
    () => this.framed() || this.magnified() || this.look() !== 'open',
  );
  protected readonly eyes = computed(() => eyesOf(this.part(), this.magnified(), this.spread()));
  protected readonly plainColor = computed(() =>
    this.ink() === PUPIL_COLOR ? PLAIN_COLOR : this.ink(),
  );
  protected readonly plainEyes = computed(() => {
    const { left, right } = this.expression();
    return this.eyes().map((eye, index) =>
      index === 0
        ? plainEyeOf(eye, left, left.slant, this.spread())
        : plainEyeOf(eye, right, -right.slant, this.spread()),
    );
  });
  /** Lids are a fold of the body, a little darker; those of a visor hide its lights. */
  protected readonly lidColor = computed(() =>
    this.part() === 'visor' ? VISOR_COLOR : `color-mix(in srgb, ${this.color()} 88%, #111418)`,
  );

  /** A cheek pushing the eye up is the body itself. */
  protected readonly cheekColor = computed(() =>
    this.part() === 'visor' ? VISOR_COLOR : this.color(),
  );

  protected readonly drawnEyes = computed(() => {
    const expression = this.expression();
    return this.eyes().map((eye, index) => {
      const state = index === 0 ? expression.left : expression.right;
      // The nose is on the right of the left eye, and on the left of the other.
      const slant = index === 0 ? state.slant : -state.slant;
      const upperLid =
        this.part() === 'sleepy' ? Math.max(state.upperLid ?? -1, SLEEPY_LID) : state.upperLid;
      const lids = [
        upperLid === undefined ? undefined : lidOf(eye, upperLid, slant, 'upper'),
        state.lowerLid === undefined ? undefined : lidOf(eye, state.lowerLid, 0, 'lower'),
      ].filter((lid) => lid !== undefined);
      const pupil = Math.min(eye.radiusX, eye.radiusY) * PUPIL_SHARE * state.pupil;
      // However far it looks, a pupil stays in its eye.
      const reach = Math.max(Math.min(eye.radiusX, eye.radiusY) - pupil, 0);
      const within = (gaze: number): number => Math.min(Math.max(gaze, -reach), reach);
      return {
        eye,
        lids,
        pupil,
        shine: pupil * SHINE_SHARE,
        pupilX: eye.x + within(state.gazeX),
        pupilY: eye.y + within(state.gazeY),
        brow: state.brow === undefined ? '' : this.browOf(eye, state.brow, slant),
      };
    });
  });

  private browOf(eye: BotEye, lift: number, slant: number): string {
    const top = this.framed() || this.part() === 'visor' ? frameRadiusOf(eye) : eye.radiusY;
    const y = Math.max(eye.y - top - BROW_GAP - lift, HIGHEST_BROW);
    const drop = slant * BROW_HALF_LENGTH;
    return `M${eye.x - BROW_HALF_LENGTH} ${y - drop} Q${eye.x} ${y - 1.5} ${eye.x + BROW_HALF_LENGTH} ${y + drop}`;
  }

  protected closed(eye: BotEye): string {
    return `M${eye.x - 5} ${eye.y + 1} q5 4 10 0`;
  }

  protected crossed(eye: BotEye): string {
    return `M${eye.x - 4} ${eye.y - 4} l8 8 m0 -8 l-8 8`;
  }
}

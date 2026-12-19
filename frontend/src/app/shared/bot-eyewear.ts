import { Component, computed, input } from '@angular/core';
import type { BotEyes, BotEyewearPart } from './bot-avatar-parts';
import { eyesOf, frameRadiusOf } from './bot-expression';

const FRAME_COLOR = '#2b2d42';
/** A dark frame would vanish on the dark visor. */
const FRAME_COLOR_ON_VISOR = '#e8ebf3';

/** What a bot wears on its eyes, made to their measure. */
@Component({
  selector: 'svg:g[appBotEyewear]',
  template: `
    @if (part() === 'monocle') {
      @if (lenses().at(-1); as lens) {
        <svg:circle
          [attr.cx]="lens.x"
          [attr.cy]="lens.y"
          [attr.r]="lens.radius"
          fill="#ffffff"
          fill-opacity="0.18"
          stroke="#d9a520"
          stroke-width="2.2"
        />
        <svg:path
          [attr.d]="chainOf(lens)"
          fill="none"
          stroke="#d9a520"
          stroke-width="1.2"
          stroke-dasharray="1.5 1.2"
        />
      }
    } @else if (part() !== 'none') {
      @if (bridge(); as line) {
        <svg:path [attr.d]="line" fill="none" [attr.stroke]="frame()" stroke-width="2.2" />
      }
      @for (lens of worn(); track $index) {
        @switch (part()) {
          @case ('round') {
            <svg:circle
              [attr.cx]="lens.x"
              [attr.cy]="lens.y"
              [attr.r]="lens.radius"
              fill="#ffffff"
              fill-opacity="0.14"
              [attr.stroke]="frame()"
              stroke-width="2.2"
            />
            <svg:path [attr.d]="glintOf(lens)" class="glint" />
          }
          @case ('square') {
            <svg:rect
              [attr.x]="lens.x - lens.radius"
              [attr.y]="lens.y - lens.radius * 0.9"
              [attr.width]="lens.radius * 2"
              [attr.height]="lens.radius * 1.8"
              rx="2.5"
              fill="#ffffff"
              fill-opacity="0.14"
              [attr.stroke]="frame()"
              stroke-width="2.6"
            />
            <svg:path [attr.d]="glintOf(lens)" class="glint" />
          }
          @case ('sunglasses') {
            <svg:path [attr.d]="shadeOf(lens)" fill="#1b1d2a" stroke="#4a4f69" stroke-width="1" />
            <svg:path [attr.d]="shadeOf(lens)" [attr.fill]="gloss()" />
            <svg:path
              [attr.d]="glintOf(lens)"
              stroke="#ffffff"
              stroke-opacity="0.55"
              stroke-width="1.6"
              stroke-linecap="round"
            />
          }
        }
      }
    }
  `,
  styles: `
    .glint {
      fill: none;
      stroke: #ffffff;
      stroke-opacity: 0.6;
      stroke-width: 1.3;
      stroke-linecap: round;
    }
  `,
})
export class BotEyewear {
  readonly part = input.required<BotEyewearPart>();
  readonly eyes = input.required<BotEyes>();
  /** Whether a magnifying glass covers the last eye. */
  readonly magnified = input(false);
  /** The paint of the gloss laid over the lenses. */
  readonly gloss = input.required<string>();

  protected readonly frame = computed(() =>
    this.eyes() === 'visor' ? FRAME_COLOR_ON_VISOR : FRAME_COLOR,
  );
  protected readonly lenses = computed(() =>
    eyesOf(this.eyes()).map((eye) => ({ x: eye.x, y: eye.y, radius: frameRadiusOf(eye) })),
  );
  /** The lenses in sight: one under a magnifying glass would cross its rim. */
  protected readonly worn = computed(() =>
    this.magnified() ? this.lenses().slice(0, -1) : this.lenses(),
  );
  protected readonly bridge = computed(() => {
    const [left, right] = this.lenses();
    return right
      ? `M${left.x + left.radius} ${left.y} L${right.x - right.radius} ${right.y}`
      : undefined;
  });

  protected chainOf(lens: Lens): string {
    return `M${lens.x + lens.radius} ${lens.y + 2} q6 8 1 17`;
  }

  /** A lens flat on top and round below. */
  protected shadeOf({ x, y, radius }: Lens): string {
    const top = y - radius * 0.75;
    return (
      `M${x - radius} ${top} H${x + radius} Q${x + radius} ${y + radius} ${x} ${y + radius} ` +
      `Q${x - radius} ${y + radius} ${x - radius} ${top} Z`
    );
  }

  protected glintOf({ x, y, radius }: Lens): string {
    return `M${x - radius * 0.5} ${y + radius * 0.1} L${x - radius * 0.1} ${y - radius * 0.4}`;
  }
}

interface Lens {
  x: number;
  y: number;
  radius: number;
}

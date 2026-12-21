import { Component, input } from '@angular/core';

/** The hat of a bot, over the top of its body. Other accessories draw nothing here. */
@Component({
  selector: 'svg:g[appBotHat]',
  templateUrl: './bot-hat.html',
  styles: `
    .shine {
      fill: none;
      stroke: #ffffff;
      stroke-opacity: 0.6;
      stroke-width: 1.3;
      stroke-linecap: round;
    }
  `,
})
export class BotHat {
  readonly hat = input.required<string>();
  /** The darker shade of the body. */
  readonly shade = input.required<string>();
  /** The color of the lines, readable on the body. */
  readonly ink = input.required<string>();
  /** The paint of the gloss laid over a hat. */
  readonly gloss = input.required<string>();
}

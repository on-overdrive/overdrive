import { Component, input } from '@angular/core';

/** The mouth of a bot. */
@Component({
  selector: 'svg:g[appBotMouth]',
  templateUrl: './bot-mouth.html',
  styles: `
    .line {
      stroke-width: 2.6;
      stroke-linecap: round;
    }
  `,
})
export class BotMouth {
  readonly part = input.required<string>();
  readonly tongue = input(false);
  readonly ink = input.required<string>();
}

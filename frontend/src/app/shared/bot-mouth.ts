import { Component, input } from '@angular/core';

/** The mouth of a bot. */
@Component({
  selector: 'svg:g[appBotMouth]',
  template: `
    @switch (part()) {
      @case ('smile') {
        <svg:path d="M25 46.5 Q32 53.5 39 46.5" fill="none" class="line" [attr.stroke]="ink()" />
      }
      @case ('flat') {
        <svg:path d="M26 49 H38" fill="none" class="line" [attr.stroke]="ink()" />
      }
      @case ('open') {
        <svg:ellipse cx="32" cy="49.5" rx="3.6" ry="4.2" [attr.fill]="ink()" />
      }
      @case ('grin') {
        <svg:path d="M23 45.5 H41 Q40 54.5 32 54.5 Q24 54.5 23 45.5 Z" [attr.fill]="ink()" />
        <svg:path d="M25 45.5 H39 L38.4 48.6 H25.6 Z" fill="#ffffff" />
      }
      @case ('fang') {
        <svg:path d="M25 47 Q32 52 39 47" fill="none" class="line" [attr.stroke]="ink()" />
        <svg:path d="M34.2 49.6 L38 48 L37.2 53 Z" fill="#ffffff" [attr.stroke]="ink()" />
      }
      @case ('wavy') {
        <svg:path
          d="M24 49 Q26.7 45.5 29.3 49 T34.6 49 T40 49"
          fill="none"
          class="line"
          [attr.stroke]="ink()"
        />
      }
    }
    @if (tongue()) {
      <svg:path
        d="M32.5 50.5 H38.5 V54 A3 3 0 0 1 32.5 54 Z"
        fill="#ff6f91"
        [attr.stroke]="ink()"
        stroke-width="1"
      />
    }
  `,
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

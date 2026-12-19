import { Component, input } from '@angular/core';

/** The hat of a bot, over the top of its body. Other accessories draw nothing here. */
@Component({
  selector: 'svg:g[appBotHat]',
  template: `
    @switch (hat()) {
      @case ('beanie') {
        <svg:path d="M12 26 Q14 8 32 8 Q50 8 52 26 Z" [style.fill]="shade()" />
        <svg:path d="M12 26 Q14 8 32 8 Q50 8 52 26 Z" [attr.fill]="gloss()" />
        <svg:path d="M19 17 Q22 11.5 29 10.5" class="shine" />
        <svg:rect x="10" y="23" width="44" height="6" rx="3" [attr.fill]="ink()" opacity="0.35" />
        <svg:circle cx="32" cy="7" r="4" [style.fill]="shade()" />
      }
      @case ('cap') {
        <svg:path d="M13 23 Q14 7 32 7 Q50 7 51 23 Z" fill="#e5484d" />
        <svg:path d="M13 23 Q14 7 32 7 Q50 7 51 23 Z" [attr.fill]="gloss()" />
        <svg:path d="M19 16 Q22 10.5 28 9.5" class="shine" />
        <svg:path d="M32 7 V23" stroke="#b5333a" stroke-width="1.2" />
        <svg:path d="M29 20.5 Q50 17 61 24.5 Q46 26.5 29 24.5 Z" fill="#b5333a" />
        <svg:circle cx="32" cy="7" r="2" fill="#b5333a" />
      }
      @case ('top-hat') {
        <svg:path d="M20 22 L18.5 2 H45.5 L44 22 Z" fill="#3d4260" stroke="#59608a" />
        <svg:path d="M20 22 L18.5 2 H45.5 L44 22 Z" [attr.fill]="gloss()" />
        <svg:path d="M23 19 L22.2 6" class="shine" />
        <svg:path d="M19.6 16 H44.4 L44 21.5 H20 Z" fill="#e5484d" />
        <svg:ellipse cx="32" cy="22" rx="20" ry="3.4" fill="#3d4260" stroke="#59608a" />
      }
      @case ('cowboy') {
        <svg:path d="M17 22 C17 9 22 4 27 6 Q32 9 37 6 C42 4 47 9 47 22 Z" fill="#b0763f" />
        <svg:path d="M17 22 C17 9 22 4 27 6 Q32 9 37 6 C42 4 47 9 47 22 Z" [attr.fill]="gloss()" />
        <svg:path d="M21 17 Q21.5 10 25 8.5" class="shine" />
        <svg:path d="M17.2 18 H46.8 L47 22 H17 Z" fill="#6f4522" />
        <svg:path
          d="M4 16 Q9 22 18 21 H46 Q55 22 60 16 Q58 27 44 26 H20 Q6 27 4 16 Z"
          fill="#c98a4d"
        />
      }
      @case ('detective') {
        <svg:path d="M13 23 Q14 6 32 6 Q50 6 51 23 Z" fill="#a9825a" />
        <svg:path d="M13 23 Q14 6 32 6 Q50 6 51 23 Z" [attr.fill]="gloss()" />
        <svg:path d="M18 16 Q20 10 26 8.5" class="shine" />
        <svg:path
          d="M22 9 V23 M32 6 V23 M42 9 V23 M15 16 H49"
          stroke="#7c5b3a"
          stroke-width="1.1"
          opacity="0.7"
        />
        <svg:path d="M15 21 Q4 20 3 27 Q12 28.5 22 24.5 Z" fill="#8a6743" />
        <svg:path d="M49 21 Q60 20 61 27 Q52 28.5 42 24.5 Z" fill="#8a6743" />
        <svg:path d="M13 23 Q32 19 51 23 L50 25.5 Q32 22 14 25.5 Z" fill="#7c5b3a" />
        <svg:path d="M32 6 L25 2.5 V8.5 Z M32 6 L39 2.5 V8.5 Z" fill="#7c5b3a" />
      }
      @case ('wizard') {
        <svg:path d="M17 23 L29 6 Q33 0 42 3 Q38 5 40 10 L47 23 Z" fill="#6a5acd" />
        <svg:path d="M17 23 L29 6 Q33 0 42 3 Q38 5 40 10 L47 23 Z" [attr.fill]="gloss()" />
        <svg:path d="M25 17 L31 8" class="shine" />
        <svg:ellipse cx="32" cy="23" rx="22" ry="3.8" fill="#5546b0" />
        <svg:path
          d="M28 12 l1.1 2.3 2.5 .3 -1.8 1.8 .4 2.5 -2.2 -1.2 -2.2 1.2 .4 -2.5 -1.8 -1.8 2.5 -.3 Z"
          fill="#ffd166"
        />
        <svg:circle cx="38" cy="16" r="1.5" fill="#ffd166" />
      }
      @case ('crown') {
        <svg:path
          d="M15 24 L12 8 L23 15 L32 4 L41 15 L52 8 L49 24 Q32 20 15 24 Z"
          fill="#ffcf4a"
          stroke="#d9a520"
          stroke-width="1.2"
          stroke-linejoin="round"
        />
        <svg:path
          d="M15 24 L12 8 L23 15 L32 4 L41 15 L52 8 L49 24 Q32 20 15 24 Z"
          [attr.fill]="gloss()"
        />
        <svg:path d="M17 20 L15.5 12" class="shine" />
        <svg:circle cx="32" cy="16" r="2.4" fill="#e5484d" />
        <svg:circle cx="21.5" cy="18.5" r="1.7" fill="#3e9bf0" />
        <svg:circle cx="42.5" cy="18.5" r="1.7" fill="#30a46c" />
      }
    }
  `,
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

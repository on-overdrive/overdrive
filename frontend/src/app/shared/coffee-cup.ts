import { Component, input } from '@angular/core';

/** A cup of coffee, its steam rising while it is hot. */
@Component({
  selector: 'app-coffee-cup',
  template: `
    <svg
      viewBox="0 0 24 24"
      [attr.width]="size()"
      [attr.height]="size()"
      aria-hidden="true"
      [class.hot]="hot()"
      [class.slow]="slow()"
    >
      @if (hot()) {
        <g class="steams">
          <path class="steam" d="M7.6 8.6c-1.1-1.2 1.1-2.1 0-3.4s1-2.2 0-3.4" />
          <path class="steam" d="M10.6 8.6c-1.1-1.2 1.1-2.1 0-3.4s1-2.2 0-3.4" />
          <path class="steam" d="M13.6 8.6c-1.1-1.2 1.1-2.1 0-3.4s1-2.2 0-3.4" />
        </g>
      }
      <g class="body">
        <path class="handle" d="M16.6 12.4h1.2a2.3 2.3 0 0 1 0 4.6h-1.6" />
        <path class="cup" d="M4.6 10.6h12v4.6a4.4 4.4 0 0 1-4.4 4.4H9a4.4 4.4 0 0 1-4.4-4.4z" />
        <ellipse class="coffee" cx="10.6" cy="11.4" rx="5.1" ry="0.9" />
        <path class="saucer" d="M3 21.6h15.2" />
      </g>
    </svg>
  `,
  styles: `
    :host {
      display: inline-flex;
      color: var(--color-text-subtle);
    }
    svg {
      overflow: visible;
    }
    .hot {
      color: var(--color-accent);
    }
    /* Without its steam the cup fills only the bottom of the box: it rises to
       its middle, and sinks back as the steam takes the top. */
    .body {
      transform: translateY(-4.5px);
      transition: transform var(--duration-fast) ease-out;
    }
    .hot .body {
      transform: none;
    }
    .cup,
    .handle,
    .saucer,
    .steam {
      fill: none;
      stroke: currentColor;
      stroke-linecap: round;
      stroke-linejoin: round;
      stroke-width: 1.6;
    }
    .cup {
      fill: color-mix(in srgb, currentColor 14%, transparent);
    }
    .coffee {
      fill: #7a4a2a;
      opacity: 0;
    }
    .hot .coffee {
      opacity: 1;
    }
    .steam {
      stroke-width: 1.3;
      opacity: 0;
      transform-box: fill-box;
      transform-origin: 50% 100%;
      animation: rise 2.6s ease-out infinite;
    }
    .steam:nth-child(2) {
      animation-delay: 0.85s;
    }
    .steam:nth-child(3) {
      animation-delay: 1.7s;
    }
    /* Low power: the same steam, drawn less often. */
    .slow .steam {
      animation-duration: 5.2s;
    }
    .slow .steam:nth-child(2) {
      animation-delay: 1.7s;
    }
    .slow .steam:nth-child(3) {
      animation-delay: 3.4s;
    }
    @keyframes rise {
      0% {
        opacity: 0;
        transform: translateY(2px) scaleY(0.7);
      }
      30% {
        opacity: 0.85;
      }
      70% {
        transform: translate(0.6px, -2px) scaleY(1);
      }
      100% {
        opacity: 0;
        transform: translate(-0.4px, -4px) scaleY(1.1);
      }
    }
    @media (prefers-reduced-motion: reduce) {
      .steam {
        opacity: 0.6;
        animation: none;
      }
    }
  `,
})
export class CoffeeCup {
  /** Whether steam rises from the cup. */
  readonly hot = input(false);
  /** Whether the steam rises slowly, to spare the battery. */
  readonly slow = input(false);
  readonly size = input(18);
}

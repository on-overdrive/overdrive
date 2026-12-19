import { Component, input } from '@angular/core';
import { TaskStatus } from '@backend/domain';
import { Icon } from './icon';

/**
 * A small mark telling the status of a task at a glance: a spinner while the
 * agent works, a check once it finished, a badge with a question mark
 * when it asks something, else a colored dot.
 */
@Component({
  selector: 'app-status-dot',
  imports: [Icon],
  template: `
    @if (status() === 'completed') {
      <app-icon name="check" [size]="12" />
    } @else if (status() === 'waitingForInput') {
      <span class="question" aria-hidden="true">?</span>
    }
  `,
  host: {
    '[attr.data-status]': 'status()',
    '[attr.title]': 'label()',
    role: 'img',
    '[attr.aria-label]': 'label()',
  },
  styles: `
    :host {
      display: inline-block;
      flex: none;
      width: 8px;
      height: 8px;
      border-radius: 50%;
      background: var(--color-status-idle);
    }
    /* A working agent spins. The negative margin keeps the room of a dot, so
       rows do not move when the status changes. */
    :host([data-status='running']),
    :host([data-status='creating']) {
      box-sizing: border-box;
      width: 10px;
      height: 10px;
      margin-inline: -1px;
      margin-bottom: -2px;
      border: 2px solid color-mix(in srgb, var(--color-status-running) 25%, transparent);
      border-top-color: var(--color-status-running);
      background: none;
      animation: spin 0.8s linear infinite;
    }
    /* The marks are wider than a dot but take its room, as the spinner does. */
    :host([data-status='completed']) {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 12px;
      height: 12px;
      margin: -2px;
      background: none;
      font-weight: 700;
      -webkit-text-stroke: 0.6px currentColor;
    }
    /* A question calls for the user: a filled badge in a ring. It
       stays still: it can wait for hours, and an animated shadow is painted
       again at every frame. */
    :host([data-status='waitingForInput']) {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 12px;
      height: 12px;
      margin: -2px;
      background: var(--color-status-waiting);
      color: var(--color-background);
      box-shadow: 0 0 0 3px color-mix(in srgb, var(--color-status-waiting) 20%, transparent);
    }
    .question {
      font-family: var(--font-sans);
      font-size: 9px;
      font-weight: 800;
      line-height: 1;
      transform: translateY(0.25px);
    }
    :host([data-status='completed']) {
      color: var(--color-status-completed);
    }
    :host([data-status='failed']) {
      background: var(--color-status-failed);
    }
    @keyframes spin {
      to {
        transform: rotate(360deg);
      }
    }
    @media (prefers-reduced-motion: reduce) {
      :host([data-status='running']),
      :host([data-status='creating']) {
        animation-duration: 3s;
      }
    }
  `,
})
export class StatusDot {
  readonly status = input.required<TaskStatus>();
  readonly label = input('');
}

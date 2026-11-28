import { Component, input } from '@angular/core';
import { TaskStatus } from '@backend/domain';

/**
 * A small colored dot telling the status of a task at a glance; a spinner
 * while the agent works.
 */
@Component({
  selector: 'app-status-dot',
  template: '',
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
    :host([data-status='waitingForInput']) {
      background: var(--color-status-waiting);
      box-shadow: 0 0 0 3px color-mix(in srgb, var(--color-status-waiting) 25%, transparent);
    }
    :host([data-status='completed']) {
      background: var(--color-status-completed);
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

import { Component, input } from '@angular/core';
import { TaskStatus } from '@backend/domain';

/** A small colored dot telling the status of a task at a glance. */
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
    :host([data-status='running']),
    :host([data-status='creating']) {
      background: var(--color-status-running);
      animation: pulse 1.4s ease-in-out infinite;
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
    @keyframes pulse {
      50% {
        opacity: 0.35;
      }
    }
  `,
})
export class StatusDot {
  readonly status = input.required<TaskStatus>();
  readonly label = input('');
}

import { Component, input } from '@angular/core';
import { TaskStatus } from '@backend/domain';
import { Icon } from '../icon/icon';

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
  styleUrl: './status-dot.css',
})
export class StatusDot {
  readonly status = input.required<TaskStatus>();
  readonly label = input('');
}

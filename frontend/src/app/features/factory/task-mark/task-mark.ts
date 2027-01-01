import { Component, input } from '@angular/core';
import { Owner } from '@backend/features/workflows';
import { Icon, type IconName } from '@shared/icon/icon';
import type { TestBadge } from '../test-badge';

/** One lap of the light around the mark of a working task, as in the styles. */
const LAP_SECONDS = 2.5;

/**
 * A small filled shape with an icon: a square for the agents, round for the
 * user. A light runs around that of an agent at work. It widens to tell how far
 * the tests of the user are, in red when a case fails.
 */
@Component({
  selector: 'app-task-mark',
  imports: [Icon],
  templateUrl: './task-mark.html',
  host: {
    'aria-hidden': 'true',
    '[class.human]': 'owner() === human',
    '[class.wide]': 'tests()',
    '[style.background]': 'tests()?.failed ? failing : color()',
  },
  styleUrl: './task-mark.css',
})
export class TaskMark {
  readonly icon = input.required<IconName>();
  readonly color = input.required<string>();
  readonly owner = input.required<Owner>();
  readonly working = input(false);
  readonly tests = input<TestBadge>();
  protected readonly failing = 'var(--color-status-failed)';
  protected readonly iconSize = 14;
  protected readonly human = Owner.OwnerHuman;
  /** Each light starts elsewhere, so that several do not turn in step. */
  protected readonly start = `${-Math.random() * LAP_SECONDS}s`;
}

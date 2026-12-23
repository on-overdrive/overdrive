import { Component, input } from '@angular/core';
import { Owner } from '@backend/features/workflows';
import { Icon, type IconName } from '@shared/icon/icon';

/** A small filled shape with an icon: a square for the agents, round for the user. */
@Component({
  selector: 'app-task-mark',
  imports: [Icon],
  template: '<app-icon [name]="icon()" [size]="iconSize" />',
  host: {
    'aria-hidden': 'true',
    '[class.human]': 'owner() === human',
    '[style.background]': 'color()',
  },
  styleUrl: './task-mark.css',
})
export class TaskMark {
  readonly icon = input.required<IconName>();
  readonly color = input.required<string>();
  readonly owner = input.required<Owner>();
  protected readonly iconSize = 14;
  protected readonly human = Owner.OwnerHuman;
}

import { Component, input, output } from '@angular/core';
import { Icon } from '@shared/icon/icon';

/** The name of a branch, which opens a menu to choose another one. */
@Component({
  selector: 'app-branch-button',
  imports: [Icon],
  templateUrl: './branch-button.html',
  styleUrl: './branch-button.css',
})
export class BranchButton {
  readonly branch = input.required<string>();
  /** What a click does, already translated. */
  readonly hint = input.required<string>();
  readonly disabled = input(false);
  /** Gives the button, for the menu to open under it. */
  readonly pressed = output<HTMLElement>();

  protected press(event: MouseEvent): void {
    event.stopPropagation();
    this.pressed.emit(event.currentTarget as HTMLElement);
  }
}

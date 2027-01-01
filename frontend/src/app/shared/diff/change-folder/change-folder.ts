import { Component, input, output } from '@angular/core';
import { Icon } from '@shared/icon/icon';
import type { ChangeRow } from '../change-tree';

/** A folder of the changes shown as a tree, with the actions given inside it. */
@Component({
  selector: 'app-change-folder',
  imports: [Icon],
  templateUrl: './change-folder.html',
  styleUrl: './change-folder.css',
})
export class ChangeFolder {
  readonly folder = input.required<Extract<ChangeRow, { kind: 'folder' }>>();
  readonly collapsed = input(false);
  readonly toggled = output();
}

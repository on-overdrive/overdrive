import { Component, input, output } from '@angular/core';
import { Icon } from '@shared/icon/icon';

/** What a folder shows; the files of a worktree have no counts of lines. */
interface FolderSummary {
  path: string;
  name: string;
  additions?: number;
  deletions?: number;
}

/** A folder of files shown as a tree, with the actions given inside it. */
@Component({
  selector: 'app-change-folder',
  imports: [Icon],
  templateUrl: './change-folder.html',
  styleUrl: './change-folder.css',
})
export class ChangeFolder {
  readonly folder = input.required<FolderSummary>();
  readonly collapsed = input(false);
  readonly toggled = output();
}

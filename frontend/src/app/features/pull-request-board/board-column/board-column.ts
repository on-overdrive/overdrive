import { Component, input } from '@angular/core';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { BoardColumn } from '../board-columns';
import { PullRequestCard } from '../pull-request-card/pull-request-card';

/** A column of the board: its title, its count and its cards. */
@Component({
  selector: 'app-board-column',
  imports: [TranslatePipe, Icon, PullRequestCard],
  templateUrl: './board-column.html',
  styleUrl: './board-column.css',
})
export class BoardColumnView {
  readonly column = input.required<BoardColumn>();
  readonly showAuthor = input(true);
}

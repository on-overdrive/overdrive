import { Component, input } from '@angular/core';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { BoardColumn } from './board-columns';
import { PullRequestCard } from './pull-request-card';

/** A column of the board: its title, its count and its cards. */
@Component({
  selector: 'app-board-column',
  imports: [TranslatePipe, Icon, PullRequestCard],
  template: `
    @let column = this.column();
    <header [style.--column-color]="column.color" [title]="column.hint | t">
      <app-icon [name]="column.icon" [size]="14" />
      <h3>{{ column.title | t }}</h3>
      <span class="count">{{ column.pullRequests.length }}</span>
    </header>
    <div class="cards">
      @for (pullRequest of column.pullRequests; track pullRequest.url) {
        <app-pull-request-card [pullRequest]="pullRequest" [showAuthor]="showAuthor()" />
      } @empty {
        <p class="empty">{{ 'Nothing here' | t }}</p>
      }
    </div>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-width: 260px;
      min-height: 0;
      border-radius: var(--radius-lg);
      background: var(--color-background);
    }
    header {
      display: flex;
      align-items: center;
      gap: var(--space-2);
      padding: var(--space-4);
      border-radius: var(--radius-lg) var(--radius-lg) 0 0;
      background: var(--column-color);
      color: var(--color-on-accent);
    }
    h3 {
      margin: 0;
      color: inherit;
      font-size: var(--text-sm);
      font-weight: 600;
    }
    .count {
      margin-inline-start: auto;
      padding: 0 6px;
      border-radius: 999px;
      background: rgba(255, 255, 255, 0.22);
      color: inherit;
      font-family: var(--font-mono);
      font-size: var(--text-xs);
    }
    .cards {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
      padding: var(--space-3);
      overflow-y: auto;
    }
    .empty {
      margin: var(--space-4) 0;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      text-align: center;
    }
  `,
})
export class BoardColumnView {
  readonly column = input.required<BoardColumn>();
  readonly showAuthor = input(true);
}

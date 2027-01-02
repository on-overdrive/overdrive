import { Component, effect, inject } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { Icon } from '@shared/icon/icon';
import { FactoryHistoryStore } from '../factory-history-store';

const SEARCH_DELAY_MILLISECONDS = 250;

/** Looks for a text in the whole history, once the user stops typing. */
@Component({
  selector: 'app-factory-history-search',
  imports: [Icon, IconButton, TranslatePipe],
  templateUrl: './factory-history-search.html',
  styleUrl: './factory-history-search.css',
})
export class FactoryHistorySearch {
  protected readonly store = inject(FactoryHistoryStore);

  constructor() {
    let known = this.store.typed();
    effect((onCleanup) => {
      const typed = this.store.typed();
      if (typed === known) {
        return;
      }
      known = typed;
      const delay = typed ? SEARCH_DELAY_MILLISECONDS : 0;
      const timer = setTimeout(() => void this.store.read(), delay);
      onCleanup(() => clearTimeout(timer));
    });
  }

  protected clear(): void {
    this.store.typed.set('');
  }

  /** With nothing to clear, the key is for what is around. */
  protected leave(event: Event): void {
    if (this.store.typed()) {
      event.preventDefault();
      event.stopPropagation();
      this.clear();
    }
  }
}

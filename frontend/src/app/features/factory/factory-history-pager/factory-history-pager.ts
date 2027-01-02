import { Component, input, output } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';

/** Turns the pages of the history. */
@Component({
  selector: 'nav[app-factory-history-pager]',
  imports: [Icon, TranslatePipe],
  templateUrl: './factory-history-pager.html',
  styleUrl: './factory-history-pager.css',
})
export class FactoryHistoryPager {
  readonly page = input.required<number>();
  readonly pages = input.required<number>();
  readonly turned = output<number>();

  /** At an end, the button does nothing but keeps the focus. */
  protected turn(step: number): void {
    const page = this.page() + step;
    if (page >= 1 && page <= this.pages()) {
      this.turned.emit(page);
    }
  }
}

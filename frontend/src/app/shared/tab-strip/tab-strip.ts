import {
  Component,
  DestroyRef,
  ElementRef,
  afterNextRender,
  inject,
  input,
  model,
  output,
  signal,
  viewChild,
} from '@angular/core';
import { Icon, type IconName } from '../icon/icon';
import { ShortcutPopupTrigger } from '../shortcut-popup-trigger';

/** A tab of a tab strip. */
export interface TabDefinition {
  identifier: string;
  label: string;
  icon?: IconName;
  count?: number;
  /** The command that shows the tab, whose shortcut shows on hover. */
  command?: string;
}

/**
 * A row of tabs; the selected tab is a two-way binding. Reorderable, its
 * tabs are dragged to a new place; a right click asks for a menu. The tabs
 * that have an icon drop their label only when the labels do not all fit,
 * so a strip with few tabs keeps them even when it is narrow.
 */
@Component({
  selector: 'app-tab-strip',
  imports: [Icon, ShortcutPopupTrigger],
  host: { '[class.compact]': 'compact()' },
  templateUrl: './tab-strip.html',
  styleUrl: './tab-strip.css',
})
export class TabStrip {
  readonly tabs = input.required<TabDefinition[]>();
  readonly selected = model.required<string>();
  /** Whether the tabs can be dragged to a new place. */
  readonly reorderable = input(false);
  /** The identifiers of the tabs in their new order, after a drag. */
  readonly reordered = output<string[]>();
  /** A right click on a tab, or on the strip with an empty identifier. */
  readonly menuRequested = output<{ event: MouseEvent; identifier: string }>();

  /** Whether the labels of the tabs with an icon are hidden, for lack of room. */
  protected readonly compact = signal(false);
  private readonly measure = viewChild.required<ElementRef<HTMLElement>>('measure');
  private readonly list = viewChild.required<ElementRef<HTMLElement>>('list');
  private readonly trailing = viewChild.required<ElementRef<HTMLElement>>('trailing');

  constructor() {
    const observer = new ResizeObserver(() => this.fit());
    afterNextRender(() => {
      // The strip, the labels and the trailing tools each change its fit.
      observer.observe(this.list().nativeElement);
      observer.observe(this.measure().nativeElement);
      observer.observe(this.trailing().nativeElement);
    });
    inject(DestroyRef).onDestroy(() => observer.disconnect());
  }

  /** Hides the labels when the tabs with them and the trailing tools overflow the strip. */
  private fit(): void {
    const list = this.list().nativeElement;
    const style = getComputedStyle(list);
    const available =
      list.clientWidth - parseFloat(style.paddingLeft) - parseFloat(style.paddingRight);
    const trailing = this.trailing().nativeElement.offsetWidth;
    const needed =
      this.measure().nativeElement.offsetWidth +
      (trailing > 0 ? trailing + parseFloat(style.columnGap || '0') : 0);
    this.compact.set(needed > available);
  }

  protected readonly dragged = signal('');
  protected readonly dropTarget = signal<{ identifier: string; before: boolean } | undefined>(
    undefined,
  );

  protected requestMenu(event: MouseEvent, identifier: string): void {
    event.stopPropagation();
    this.menuRequested.emit({ event, identifier });
  }

  protected startDrag(event: DragEvent, identifier: string): void {
    if (!this.reorderable()) {
      return;
    }
    this.dragged.set(identifier);
    event.dataTransfer?.setData('text/plain', identifier);
    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = 'move';
    }
  }

  protected dragOver(event: DragEvent, identifier: string): void {
    if (!this.dragged()) {
      return;
    }
    event.preventDefault();
    const bounds = (event.currentTarget as HTMLElement).getBoundingClientRect();
    const before = event.clientX < bounds.left + bounds.width / 2;
    this.dropTarget.set(identifier === this.dragged() ? undefined : { identifier, before });
  }

  protected drop(event: DragEvent): void {
    const dragged = this.dragged();
    const target = this.dropTarget();
    event.preventDefault();
    this.endDrag();
    if (!dragged || !target) {
      return;
    }
    const order = this.tabs()
      .map((tab) => tab.identifier)
      .filter((identifier) => identifier !== dragged);
    const index = order.indexOf(target.identifier) + (target.before ? 0 : 1);
    order.splice(index, 0, dragged);
    this.reordered.emit(order);
  }

  protected endDrag(): void {
    this.dragged.set('');
    this.dropTarget.set(undefined);
  }
}

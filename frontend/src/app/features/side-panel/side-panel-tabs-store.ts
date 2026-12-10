import { Injectable, effect, signal } from '@angular/core';
import { moveTab, reorderTabs, type TabArrangement } from './side-panel-tabs';

const ARRANGEMENT_STORAGE_KEY = 'overdrive.side-panel.tabs';

/** How the user arranged the tabs of the side panel, kept between launches. */
@Injectable({ providedIn: 'root' })
export class SidePanelTabsStore {
  readonly arrangement = signal<TabArrangement>(readArrangement());

  constructor() {
    effect(() => {
      try {
        localStorage.setItem(ARRANGEMENT_STORAGE_KEY, JSON.stringify(this.arrangement()));
      } catch {
        // The arrangement lasts until the window closes.
      }
    });
  }

  isHidden(identifier: string): boolean {
    return this.arrangement().hidden.includes(identifier);
  }

  toggleHidden(identifier: string): void {
    this.arrangement.update(({ order, hidden }) => ({
      order,
      hidden: hidden.includes(identifier)
        ? hidden.filter((other) => other !== identifier)
        : [...hidden, identifier],
    }));
  }

  /** Takes the new order of the visible tabs, dragged by the user. */
  reorder(visibleOrder: string[], allTabs: readonly string[]): void {
    this.arrangement.update(({ order, hidden }) => ({
      order: reorderTabs(this.fullOrder(order, allTabs), visibleOrder),
      hidden,
    }));
  }

  /** Moves a tab one place among the visible ones, to the left or the right. */
  shift(
    identifier: string,
    step: -1 | 1,
    visible: readonly string[],
    allTabs: readonly string[],
  ): void {
    const index = visible.indexOf(identifier);
    const target = visible[index + step];
    if (index < 0 || target === undefined) {
      return;
    }
    const swapped = [...visible];
    swapped[index] = target;
    swapped[index + step] = identifier;
    this.reorder(swapped, allTabs);
  }

  /** Moves a tab before another one. */
  move(identifier: string, before: string | undefined, allTabs: readonly string[]): void {
    this.arrangement.update(({ order, hidden }) => ({
      order: moveTab(this.fullOrder(order, allTabs), identifier, before),
      hidden,
    }));
  }

  reset(): void {
    this.arrangement.set({ order: [], hidden: [] });
  }

  private fullOrder(order: readonly string[], allTabs: readonly string[]): string[] {
    return [...order, ...allTabs.filter((identifier) => !order.includes(identifier))];
  }
}

function readArrangement(): TabArrangement {
  try {
    const stored = JSON.parse(
      localStorage.getItem(ARRANGEMENT_STORAGE_KEY) ?? '{}',
    ) as Partial<TabArrangement>;
    return {
      order: Array.isArray(stored.order) ? stored.order : [],
      hidden: Array.isArray(stored.hidden) ? stored.hidden : [],
    };
  } catch {
    return { order: [], hidden: [] };
  }
}

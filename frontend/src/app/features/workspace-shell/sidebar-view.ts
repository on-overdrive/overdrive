import { computed, inject, type Signal } from '@angular/core';
import { BotsStore } from '@core/workspace/bots-store';
import { SelectionStore, type SidebarView } from '@core/workspace/selection-store';

/** The view the sidebar shows: the bots fall back to the projects while they are off. */
export function injectSidebarView(): Signal<SidebarView> {
  const selection = inject(SelectionStore);
  const bots = inject(BotsStore);
  return computed(() =>
    selection.sidebarView() === 'bots' && !bots.enabled() ? 'projects' : selection.sidebarView(),
  );
}

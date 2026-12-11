import { Injectable, effect, signal } from '@angular/core';

/** Where the projects folded in the sidebar are kept between sessions. */
const COLLAPSED_STORAGE_KEY = 'overdrive.sidebar.collapsed-projects';

/** The projects folded in the sidebar, kept between sessions. */
@Injectable({ providedIn: 'root' })
export class CollapsedProjectsStore {
  private readonly collapsed = signal<ReadonlySet<string>>(readCollapsed());

  constructor() {
    effect(() => {
      try {
        localStorage.setItem(COLLAPSED_STORAGE_KEY, JSON.stringify([...this.collapsed()]));
      } catch {
        // The folds apply to this session only.
      }
    });
  }

  isExpanded(projectId: string): boolean {
    return !this.collapsed().has(projectId);
  }

  toggle(projectId: string): void {
    this.collapsed.update((current) => {
      const next = new Set(current);
      if (!next.delete(projectId)) {
        next.add(projectId);
      }
      return next;
    });
  }
}

function readCollapsed(): ReadonlySet<string> {
  try {
    const saved: unknown = JSON.parse(localStorage.getItem(COLLAPSED_STORAGE_KEY) ?? '[]');
    return new Set(
      Array.isArray(saved) ? saved.filter((id): id is string => typeof id === 'string') : [],
    );
  } catch {
    return new Set();
  }
}

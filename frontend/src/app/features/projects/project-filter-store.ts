import { Injectable, computed, effect, inject, signal } from '@angular/core';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { DEFAULT_PROJECT_FILTER, filtering, type ProjectFilter } from './project-filter';
import { sidebarEntries } from './sidebar-entries';

/** Where the filter of the sidebar is kept between sessions. */
const FILTER_STORAGE_KEY = 'overdrive.sidebar.project-filter';

/** The filter and order of the projects of the sidebar, kept between sessions. */
@Injectable({ providedIn: 'root' })
export class ProjectFilterStore {
  private readonly projects = inject(ProjectsStore);
  private readonly tasks = inject(TasksStore);

  readonly filter = signal<ProjectFilter>(readFilter());
  /** Whether a filter hides some projects. */
  readonly filtering = computed(() => filtering(this.filter()));
  /** The groups and projects the sidebar lists, in their order. */
  readonly entries = computed(() =>
    sidebarEntries(
      this.projects.groups(),
      this.projects.visible(),
      this.tasks.tasks(),
      this.filter(),
    ),
  );
  /** The projects the sidebar lists, in its order: members of a group together. */
  readonly listed = computed(() =>
    this.entries().flatMap((entry) => (entry.kind === 'group' ? entry.projects : [entry.project])),
  );
  /** Dragging reorders the custom order, the only one it makes sense in. */
  readonly reorderable = computed(() => this.filter().sort === 'custom');

  constructor() {
    effect(() => {
      // The text is a search of the moment: only the choices are kept.
      const { show, sort } = this.filter();
      try {
        localStorage.setItem(FILTER_STORAGE_KEY, JSON.stringify({ show, sort }));
      } catch {
        // The choice applies to this session only.
      }
    });
  }

  change(change: Partial<ProjectFilter>): void {
    this.filter.update((filter) => ({ ...filter, ...change }));
  }

  reset(): void {
    this.filter.set(DEFAULT_PROJECT_FILTER);
  }
}

function readFilter(): ProjectFilter {
  try {
    const saved = JSON.parse(
      localStorage.getItem(FILTER_STORAGE_KEY) ?? '{}',
    ) as Partial<ProjectFilter>;
    return { ...DEFAULT_PROJECT_FILTER, show: saved.show ?? 'all', sort: saved.sort ?? 'custom' };
  } catch {
    return DEFAULT_PROJECT_FILTER;
  }
}

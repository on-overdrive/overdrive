import { Component, computed, inject, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Project, Task } from '@backend/domain';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { branchFoldKey, CollapsedProjectsStore } from './collapsed-projects-store';
import { ProjectFilterStore } from './project-filter-store';
import { SidebarReveal } from './sidebar-reveal';

const PROJECT = { id: 'project', name: 'api', path: '/api', groupId: 'group' } as Project;
const TASK = { id: 'task', projectId: 'project', branch: 'topic' } as Task;

/** Shows the row of the task only once its project is unfolded, as the sidebar does. */
@Component({
  template: `<div class="sidebar">
    @if (expanded()) {
      <button type="button" class="selected"></button>
    }
  </div>`,
})
class FoldedSidebar {
  private readonly collapsed = inject(CollapsedProjectsStore);
  protected readonly expanded = computed(() => this.collapsed.isExpanded('project'));
}

describe('SidebarReveal', () => {
  const scrollIntoView = vi.fn();
  const original = Element.prototype.scrollIntoView;

  beforeEach(() => {
    localStorage.clear();
    scrollIntoView.mockReset();
    Element.prototype.scrollIntoView = scrollIntoView;
    TestBed.configureTestingModule({
      providers: [
        {
          provide: ProjectsStore,
          useValue: { groups: signal([]), visible: signal([PROJECT]) },
        },
        { provide: TasksStore, useValue: { tasks: signal([TASK]) } },
      ],
    });
  });

  afterEach(() => {
    Element.prototype.scrollIntoView = original;
  });

  it('unfolds the project, its group and the branch, then scrolls to the row', async () => {
    const collapsed = TestBed.inject(CollapsedProjectsStore);
    const folds = ['project', 'group', branchFoldKey('topic')];
    [...folds, 'other'].forEach((id) => collapsed.toggle(id));
    const fixture = TestBed.createComponent(FoldedSidebar);
    await fixture.whenStable();

    TestBed.inject(SidebarReveal).reveal(TASK);
    await fixture.whenStable();

    expect(folds.every((id) => collapsed.isExpanded(id))).toBe(true);
    expect(collapsed.isExpanded('other')).toBe(false);
    expect(scrollIntoView).toHaveBeenCalledTimes(1);
  });

  it('lifts a filter only when it hides the project', () => {
    const filters = TestBed.inject(ProjectFilterStore);
    const reveal = TestBed.inject(SidebarReveal);
    filters.change({ text: 'api', sort: 'name' });
    reveal.reveal(TASK);
    expect(filters.filter().text).toBe('api');

    filters.change({ text: 'web' });
    reveal.reveal(TASK);
    expect(filters.filter()).toEqual({ text: '', show: 'all', sort: 'name' });
  });
});

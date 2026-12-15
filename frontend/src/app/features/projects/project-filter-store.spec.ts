import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { ProjectFilterStore } from './project-filter-store';

describe('ProjectFilterStore', () => {
  const place = vi.fn();

  beforeEach(() => {
    localStorage.clear();
    place.mockReset();
    TestBed.configureTestingModule({
      providers: [
        {
          provide: ProjectsStore,
          useValue: { groups: signal([]), visible: signal([]), place },
        },
        { provide: TasksStore, useValue: { tasks: signal([]) } },
      ],
    });
  });

  it('goes back to the order of the user when a project is dropped in another one', async () => {
    const store = TestBed.inject(ProjectFilterStore);
    store.change({ sort: 'recent' });
    await store.place('a', 'b', 'after');
    expect(place).toHaveBeenCalledWith('a', 'b', 'after');
    expect(store.filter().sort).toBe('custom');
    expect(TestBed.inject(ToastStore).toasts()).toHaveLength(1);
  });

  it('keeps the sort and tells the failure when the drop fails', async () => {
    place.mockRejectedValue(new Error('locked'));
    const store = TestBed.inject(ProjectFilterStore);
    store.change({ sort: 'name' });
    await store.place('a', 'b', 'after');
    expect(store.filter().sort).toBe('name');
    expect(TestBed.inject(ToastStore).toasts()[0]?.tone).toBe('error');
  });
});

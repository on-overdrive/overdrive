import { provideZonelessChangeDetection, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TaskStatus, type Task } from '@backend/domain';
import type { Bot } from '@backend/features/bots';
import { AttentionReporter } from './attention-reporter';
import { BotsStore } from './bots-store';
import { ProjectsStore } from './projects-store';
import { SelectionStore } from './selection-store';
import { TasksStore } from './tasks-store';

const task = (id: string, status: TaskStatus) => ({ id, status }) as Task;

describe('the call of the bots', () => {
  let tasks: TasksStore;
  let bots: BotsStore;

  beforeEach(() => {
    // Out of the window of the application, the stores call no backend.
    vi.stubGlobal('_wails', undefined);
    localStorage.clear();
    TestBed.configureTestingModule({
      providers: [
        provideZonelessChangeDetection(),
        { provide: ProjectsStore, useValue: { projects: signal([]) } },
      ],
    });
    tasks = TestBed.inject(TasksStore);
    bots = TestBed.inject(BotsStore);
    bots.bots.set([
      { id: 'marvin', taskId: 'marvin-task' },
      { id: 'bob', taskId: 'bob-task' },
    ] as Bot[]);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  it('tells the most urgent status of the bots, and leaves the projects out', () => {
    tasks.tasks.set([task('project-task', TaskStatus.TaskStatusWaitingForInput)]);
    expect(bots.call()).toBeUndefined();

    tasks.tasks.set([
      task('marvin-task', TaskStatus.TaskStatusCompleted),
      task('bob-task', TaskStatus.TaskStatusFailed),
    ]);
    expect(bots.call()).toBe(TaskStatus.TaskStatusFailed);

    tasks.tasks.set([
      task('marvin-task', TaskStatus.TaskStatusWaitingForInput),
      task('bob-task', TaskStatus.TaskStatusFailed),
    ]);
    expect(bots.call()).toBe(TaskStatus.TaskStatusWaitingForInput);
  });

  it('stops once the user looks at the bot', () => {
    vi.spyOn(document, 'hasFocus').mockReturnValue(true);
    tasks.tasks.set([task('marvin-task', TaskStatus.TaskStatusWaitingForInput)]);
    TestBed.inject(AttentionReporter);
    TestBed.tick();
    expect(bots.call()).toBe(TaskStatus.TaskStatusWaitingForInput);

    const selection = TestBed.inject(SelectionStore);
    selection.selectBot('marvin');
    TestBed.tick();
    selection.changeSidebarView('projects');
    expect(bots.call()).toBeUndefined();
  });
});

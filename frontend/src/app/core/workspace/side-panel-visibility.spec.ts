import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { BotsStore } from './bots-store';
import { PanelsStore } from './panels-store';
import { SelectionStore } from './selection-store';
import { SidePanelVisibility } from './side-panel-visibility';
import { TasksStore } from './tasks-store';

describe('SidePanelVisibility', () => {
  const botsEnabled = signal(true);
  const selectedTask = signal<{ id: string } | undefined>(undefined);

  beforeEach(() => {
    localStorage.clear();
    botsEnabled.set(true);
    selectedTask.set({ id: 'task' });
    TestBed.configureTestingModule({
      providers: [
        {
          provide: BotsStore,
          useValue: {
            enabled: botsEnabled,
            find: (botId: string) => (botId === 'bot' ? { id: botId } : undefined),
          },
        },
        { provide: TasksStore, useValue: { selectedTask } },
      ],
    });
  });

  it('shows the side panel of a task', () => {
    const visibility = TestBed.inject(SidePanelVisibility);
    expect(visibility.available()).toBe(true);
    expect(visibility.shown()).toBe(true);
  });

  it('closes it with a bot on screen, then puts it back with the task', () => {
    const visibility = TestBed.inject(SidePanelVisibility);
    const selection = TestBed.inject(SelectionStore);
    selection.selectBot('bot');
    expect(visibility.available()).toBe(false);
    expect(visibility.shown()).toBe(false);
    selection.select('task');
    expect(visibility.shown()).toBe(true);
  });

  it('keeps it for the task shown in place of a missing or disabled bot', () => {
    const visibility = TestBed.inject(SidePanelVisibility);
    const selection = TestBed.inject(SelectionStore);
    selection.selectBot('deleted');
    expect(visibility.shown()).toBe(true);
    selection.selectBot('bot');
    botsEnabled.set(false);
    expect(visibility.shown()).toBe(true);
  });

  it('has nothing to show without a task', () => {
    selectedTask.set(undefined);
    expect(TestBed.inject(SidePanelVisibility).available()).toBe(false);
  });

  it('stays hidden behind the factory', () => {
    const visibility = TestBed.inject(SidePanelVisibility);
    const panels = TestBed.inject(PanelsStore);
    panels.factoryEnabled.set(true);
    panels.toggleFactory();
    expect(visibility.shown()).toBe(false);
  });

  it('stays hidden behind the board', () => {
    const visibility = TestBed.inject(SidePanelVisibility);
    TestBed.inject(PanelsStore).openBoard();
    expect(visibility.shown()).toBe(false);
  });
});

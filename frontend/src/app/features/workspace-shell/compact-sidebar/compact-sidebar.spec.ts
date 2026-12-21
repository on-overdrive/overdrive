import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { TaskStatus } from '@backend/domain';
import { BotsStore } from '@core/workspace/bots-store';
import { BranchGroupsStore } from '@core/workspace/branch-groups-store';
import { SelectionStore, type SidebarView } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { BranchOpener } from '@features/projects/branch-opener';
import { ProjectFilterStore } from '@features/projects/project-filter-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { CompactSidebar } from './compact-sidebar';

describe('CompactSidebar', () => {
  const botsEnabled = signal(true);
  const project = { id: 'project', name: 'overdrive', avatarColor: '', avatarLetter: '' };
  const task = { id: 'task', title: 'Login', status: TaskStatus.TaskStatusIdle };
  const bot = { id: 'bot', name: 'Marvin', avatar: {} };

  beforeEach(() => {
    localStorage.clear();
    botsEnabled.set(true);
    TestBed.configureTestingModule({
      providers: [
        {
          provide: ProjectFilterStore,
          useValue: { entries: () => [{ kind: 'project', project }] },
        },
        {
          provide: BranchGroupsStore,
          useValue: {
            groups: () => [
              { branch: 'feature/login', projectCount: 1, members: [{ project, task }] },
            ],
            colorOf: () => 'red',
          },
        },
        {
          provide: BotsStore,
          useValue: {
            enabled: botsEnabled,
            bots: () => [bot],
            moodOf: () => 'idle',
            statusOf: () => TaskStatus.TaskStatusIdle,
          },
        },
        { provide: TasksStore, useValue: { tasks: () => [], mainOf: () => undefined } },
        { provide: WorkspaceActions, useValue: {} },
        { provide: BranchOpener, useValue: {} },
      ],
    });
  });

  function tilesOf(view: SidebarView): (string | null)[] {
    TestBed.inject(SelectionStore).changeSidebarView(view);
    const fixture = TestBed.createComponent(CompactSidebar);
    fixture.detectChanges();
    const tiles = (fixture.nativeElement as HTMLElement).querySelectorAll('.tile');
    return [...tiles].map((tile) => tile.getAttribute('aria-label'));
  }

  it('lists what the view of the sidebar lists', () => {
    expect(tilesOf('projects')).toEqual(['overdrive']);
    expect(tilesOf('branches')).toEqual(['feature/login · overdrive']);
    expect(tilesOf('bots')).toEqual(['Marvin', 'Skills & tools']);
  });

  it('shows the projects in place of the bots while they are off', () => {
    botsEnabled.set(false);
    expect(tilesOf('bots')).toEqual(['overdrive']);
  });
});

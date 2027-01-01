import { signal } from '@angular/core';
import { TaskKind } from '@backend/domain';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { UpdateStore } from '@core/updates/update-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { GlobalRunsStore } from '@features/scripts/global-runs-store';
import { StatusBar } from './status-bar';
import { StatusBarItemsStore } from '../status-bar-items-store';

describe('StatusBar', () => {
  const selectedTask = signal<object>({});

  beforeEach(() => {
    localStorage.clear();
    selectedTask.set({ branch: 'topic', title: 'Fix login', projectId: 'project' });
    TestBed.configureTestingModule({
      providers: [
        {
          provide: TasksStore,
          useValue: { selectedTask, needingAttention: signal([]) },
        },
        { provide: ProjectsStore, useValue: { find: () => ({ name: 'api' }) } },
        { provide: AgentsStore, useValue: {} },
        { provide: GlobalRunsStore, useValue: { visibleRuns: signal([]) } },
        { provide: UpdateStore, useValue: { hint: signal('') } },
        { provide: PanelsStore, useValue: {} },
        { provide: SSHConnectionsStore, useValue: { tunnels: signal([]) } },
        { provide: WorkspaceActions, useValue: {} },
      ],
    });
    // The items with stores of their own stay out of this test.
    const items = TestBed.inject(StatusBarItemsStore);
    for (const item of [
      'plugins',
      'usage',
      'remoteControl',
      'notifications',
      'stayAwake',
    ] as const) {
      items.toggle(item);
    }
  });

  it('hides and shows items from its menu, which stays open', () => {
    const fixture = TestBed.createComponent(StatusBar);
    fixture.detectChanges();
    const bar = fixture.nativeElement as HTMLElement;
    const menu = TestBed.inject(ContextMenuStore);
    const entry = (label: string): MenuItem =>
      menu.menu()!.items.find((item) => item.label === label)!;
    const choose = (label: string): void => {
      const { run } = entry(label);
      menu.close();
      run!();
      fixture.detectChanges();
    };

    bar.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true }));
    expect(entry('Branch').icon).toBe('check');
    expect(bar.textContent).toContain('topic');
    choose('Branch');
    expect(bar.textContent).not.toContain('topic');
    expect(entry('Branch').icon).toBeUndefined();
    choose('Ports');
    expect(bar.querySelector('button')).toBeNull();
    choose('Branch');
    expect(bar.textContent).toContain('topic');
  });

  it('names the task on screen, by its project alone in the project folder', () => {
    const fixture = TestBed.createComponent(StatusBar);
    fixture.detectChanges();
    const name = () =>
      (fixture.nativeElement as HTMLElement).querySelector('.task')?.textContent.trim();
    expect(name()).toBe('api · Fix login');

    selectedTask.set({ kind: TaskKind.TaskKindMain, title: 'main', projectId: 'project' });
    fixture.detectChanges();
    expect(name()).toBe('api');

    TestBed.inject(SelectionStore).botId.set('bot');
    fixture.detectChanges();
    expect(name()).toBeUndefined();
  });

  it('leaves alone a right click an item already took', () => {
    const fixture = TestBed.createComponent(StatusBar);
    fixture.detectChanges();
    const event = new MouseEvent('contextmenu', { bubbles: true, cancelable: true });
    event.preventDefault();
    (fixture.nativeElement as HTMLElement).dispatchEvent(event);
    expect(TestBed.inject(ContextMenuStore).menu()).toBeUndefined();
  });
});

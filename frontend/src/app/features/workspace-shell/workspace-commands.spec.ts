import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { TaskKind, type Project, type Task } from '@backend/domain';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { BotsStore } from '@core/workspace/bots-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { CollapsedProjectsStore } from '@features/projects/collapsed-projects-store';
import { ProjectFilterStore } from '@features/projects/project-filter-store';
import { WorkspaceCommands } from './workspace-commands';

describe('WorkspaceCommands', () => {
  let panels: PanelsStore;
  let selection: SelectionStore;
  let registry: CommandRegistry;

  beforeEach(() => {
    localStorage.clear();
    panels = TestBed.inject(PanelsStore);
    selection = TestBed.inject(SelectionStore);
    registry = TestBed.inject(CommandRegistry);
    TestBed.inject(WorkspaceCommands).register();
    panels.factoryEnabled.set(true);
    TestBed.inject(BotsStore).enabled.set(true);
  });

  afterEach(() => {
    // The registry keeps listening to the page after the test.
    registry.commands.set([]);
    document.body.replaceChildren();
    localStorage.clear();
  });

  function press(key: string, target: Element = document.body): void {
    target.dispatchEvent(
      new KeyboardEvent('keydown', { key, ctrlKey: true, altKey: true, bubbles: true }),
    );
  }

  it('gives each shortcut to one command', () => {
    const shortcuts = registry.commands().flatMap((command) => command.shortcut ?? []);
    expect(shortcuts).toEqual([...new Set(shortcuts)]);
  });

  it('opens the factory, and leaves it even from a field that holds text', () => {
    const field = document.createElement('textarea');
    field.value = 'Fix the login';
    document.body.append(field);
    press('f');
    expect(panels.factoryOpen()).toBe(true);
    press('f', field);
    expect(panels.factoryOpen()).toBe(false);
  });

  it('leaves the factory alone while the experiment is off', () => {
    panels.factoryEnabled.set(false);
    expect(registry.findAvailable('factory.open')).toBeUndefined();
  });

  const views = [
    { key: 'p', view: 'projects', from: 'branches' },
    { key: 'b', view: 'branches', from: 'projects' },
    { key: 'o', view: 'bots', from: 'projects' },
  ] as const;
  for (const { key, view, from } of views) {
    it(`shows the ${view} in place of what covers the sidebar, which stays compact`, () => {
      selection.changeSidebarView(from);
      panels.sidebarCompact.set(true);
      panels.toggleFactory();
      panels.openSettings();
      press(key);
      expect(selection.sidebarView()).toBe(view);
      expect([panels.factoryOpen(), panels.settingsOpen()]).toEqual([false, false]);
      expect(panels.sidebarCompact()).toBe(true);
    });
  }

  it('has no command for the bots while they are off', () => {
    TestBed.inject(BotsStore).enabled.set(false);
    press('o');
    expect(selection.sidebarView()).toBe('projects');
    expect(registry.findAvailable('sidebar.bots')).toBeUndefined();
  });

  describe('the next and the previous task', () => {
    const project = (id: string, position: number) =>
      ({ id, name: id, path: `/${id}`, position, groupId: '', baseBranch: 'main' }) as Project;
    const task = (id: string, projectId: string, branch: string, kind: TaskKind) =>
      ({ id, projectId, branch, kind, updatedAt: '2027-01-01T00:00:00Z' }) as Task;

    beforeEach(() => {
      TestBed.inject(ProjectsStore).projects.set([project('web', 1), project('api', 0)]);
      TestBed.inject(TasksStore).tasks.set([
        task('web-login', 'web', 'login', TaskKind.TaskKindWorktree),
        task('api-search', 'api', 'search', TaskKind.TaskKindWorktree),
        task('api-login', 'api', 'login', TaskKind.TaskKindWorktree),
        task('api-main', 'api', 'main', TaskKind.TaskKindMain),
      ]);
    });

    function walk(command: string, steps: number): string[] {
      return Array.from({ length: steps }, () => {
        registry.run(command);
        return selection.taskId();
      });
    }

    it('follow the projects of the sidebar, folded ones too, and go round', () => {
      TestBed.inject(CollapsedProjectsStore).toggle('api');
      const order = ['api-main', 'api-search', 'api-login', 'web-login'];
      expect(walk('task.next', 5)).toEqual([...order, 'api-main']);
      expect(walk('task.previous', 4)).toEqual([...order].reverse());
    });

    it('leave out what the filter hides', () => {
      TestBed.inject(ProjectFilterStore).change({ text: 'web' });
      selection.select('api-login');
      expect(walk('task.next', 2)).toEqual(['web-login', 'web-login']);
    });

    it('follow the branches while the sidebar shows them', () => {
      selection.changeSidebarView('branches');
      expect(walk('task.next', 4)).toEqual(['api-login', 'web-login', 'api-search', 'api-login']);
    });

    it('stay where they are without any task', () => {
      TestBed.inject(TasksStore).tasks.set([]);
      expect(walk('task.next', 1)).toEqual(['']);
    });
  });
});

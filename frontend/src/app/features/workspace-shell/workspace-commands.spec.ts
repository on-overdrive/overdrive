import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TaskKind, type Project, type Task } from '@backend/domain';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { BotsStore } from '@core/workspace/bots-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { CollapsedProjectsStore } from '@features/projects/collapsed-projects-store';
import { ProjectFilterStore } from '@features/projects/project-filter-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { KeyboardShortcutSettings } from '@features/settings/keyboard-shortcut-settings/keyboard-shortcut-settings';
import { I18nStore } from '@shared/i18n/i18n-store';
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

  it('keeps the brackets for the panes and the tasks, as desktops take Ctrl+Alt+arrows', () => {
    TestBed.tick();
    const shortcutOf = (identifier: string) =>
      registry.commands().find((command) => command.identifier === identifier)?.shortcut;
    expect(['pane.next', 'pane.previous', 'task.next', 'task.previous'].map(shortcutOf)).toEqual([
      'Mod+]',
      'Mod+[',
      'Mod+Shift+]',
      'Mod+Shift+[',
    ]);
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

describe('WorkspaceCommands on macOS', () => {
  let registry: CommandRegistry;
  let moved: string[];

  beforeEach(() => {
    localStorage.clear();
    vi.spyOn(navigator, 'userAgent', 'get').mockReturnValue('Macintosh; Intel Mac OS X 10_15_7');
    registry = TestBed.inject(CommandRegistry);
    moved = [];
    vi.spyOn(TestBed.inject(LayoutsStore), 'focusSibling').mockImplementation(
      (_taskId, offset) => void moved.push(`pane ${offset}`),
    );
    vi.spyOn(TestBed.inject(WorkspaceActions), 'selectSiblingTask').mockImplementation(
      (offset) => void moved.push(`task ${offset}`),
    );
    TestBed.inject(TasksStore).tasks.set([{ id: 'task' } as Task]);
    TestBed.inject(SelectionStore).select('task');
  });

  afterEach(() => {
    registry.commands.set([]);
    vi.restoreAllMocks();
    localStorage.clear();
    document.documentElement.removeAttribute('dir');
    document.documentElement.removeAttribute('lang');
  });

  function register(): void {
    TestBed.inject(WorkspaceCommands).register();
    TestBed.tick();
  }

  function press(...keys: string[]): string[] {
    moved = [];
    for (const key of keys) {
      const modifiers = { metaKey: true, altKey: true, bubbles: true };
      document.body.dispatchEvent(new KeyboardEvent('keydown', { key, code: key, ...modifiers }));
    }
    return moved;
  }

  /** The keys the settings show for a command. */
  async function keysInSettings(title: string): Promise<string | undefined> {
    const fixture = TestBed.createComponent(KeyboardShortcutSettings);
    await fixture.whenStable();
    const rows = [...(fixture.nativeElement as HTMLElement).querySelectorAll('.row')];
    const row = rows.find((element) => element.textContent?.includes(title));
    const keys = [...(row?.querySelectorAll('kbd') ?? [])].map((key) => key.textContent).join('');
    fixture.destroy();
    return keys;
  }

  it('gives each shortcut to one command', () => {
    register();
    const shortcuts = registry.commands().flatMap((command) => command.shortcut ?? []);
    expect(shortcuts).toEqual([...new Set(shortcuts)]);
  });

  it('goes through the panes and the tasks with the arrows', () => {
    register();
    expect(press('ArrowRight', 'ArrowLeft', 'ArrowDown', 'ArrowUp')).toEqual([
      'pane 1',
      'pane -1',
      'task 1',
      'task -1',
    ]);
  });

  it('goes to the pane the arrow points to, once the language reads from right to left', async () => {
    register();
    expect(await keysInSettings('Focus the next terminal')).toBe('⌘⌥→');
    const i18n = TestBed.inject(I18nStore);
    i18n.choose('ar');
    TestBed.tick();
    expect(press('ArrowRight', 'ArrowLeft', 'ArrowDown')).toEqual(['pane -1', 'pane 1', 'task 1']);
    await vi.waitFor(() => expect(i18n.t('Next task')).not.toBe('Next task'));
    expect(await keysInSettings(i18n.t('Focus the next terminal'))).toBe('⌘⌥←');
  });

  it('keeps the shortcut the user set, in both directions', () => {
    registry.changeShortcut('pane.next', 'Mod+Alt+J');
    register();
    TestBed.inject(I18nStore).choose('ar');
    TestBed.tick();
    expect(registry.findAvailable('pane.next')?.shortcut).toBe('Mod+Alt+J');
    registry.changeShortcut('pane.next', undefined);
    expect(registry.findAvailable('pane.next')?.shortcut).toBe('Mod+Alt+ArrowLeft');
  });
});

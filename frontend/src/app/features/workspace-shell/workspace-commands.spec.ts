import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { BotsStore } from '@core/workspace/bots-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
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
});

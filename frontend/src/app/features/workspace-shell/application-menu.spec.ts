import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { BotsStore } from '@core/workspace/bots-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ApplicationMenu } from './application-menu';
import { APPLICATION_MENUS } from './application-menu-layout';
import { WorkspaceCommands } from './workspace-commands';

describe('ApplicationMenu', () => {
  let registry: CommandRegistry;
  let menu: ApplicationMenu;

  beforeEach(() => {
    localStorage.clear();
    registry = TestBed.inject(CommandRegistry);
    TestBed.inject(WorkspaceCommands).register();
    menu = TestBed.inject(ApplicationMenu);
  });

  afterEach(() => {
    // The registry keeps listening to the page after the test.
    registry.commands.set([]);
    localStorage.clear();
  });

  function entryOf(command: string) {
    return menu
      .menus()
      .flatMap((item) => item.items ?? [])
      .find((item) => item.command === command);
  }

  it('names only commands that exist, each one once', () => {
    const named = APPLICATION_MENUS.flatMap((layout) => layout.entries).flatMap((entry) =>
      'command' in entry ? entry.command : [],
    );
    const known = registry.commands().map((command) => command.identifier);
    expect(named.filter((command) => !known.includes(command))).toEqual([]);
    expect(named).toEqual([...new Set(named)]);
  });

  it('shows the shortcut the user set', () => {
    registry.changeShortcut('palette.open', 'Mod+Shift+O');
    expect(entryOf('palette.open')?.shortcut).toBe('Mod+Shift+O');
  });

  it('disables what needs a task while none is selected', () => {
    expect(entryOf('task.stop')?.enabled).toBe(false);
    expect(entryOf('settings.open')?.enabled).toBe(true);
  });

  it('leaves out the experiments that are off', () => {
    const panels = TestBed.inject(PanelsStore);
    const bots = TestBed.inject(BotsStore);
    panels.factoryEnabled.set(false);
    bots.enabled.set(false);
    expect([entryOf('factory.open'), entryOf('sidebar.bots')]).toEqual([undefined, undefined]);
    panels.factoryEnabled.set(true);
    bots.enabled.set(true);
    expect(entryOf('factory.open')?.enabled).toBe(true);
    expect(entryOf('sidebar.bots')?.enabled).toBe(true);
  });
});

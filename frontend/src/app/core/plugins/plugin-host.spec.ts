import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Permission, type UserInterface } from '@backend/features/plugins';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TasksStore } from '@core/workspace/tasks-store';
import { PluginHost } from './plugin-host';
import { PluginInterfaceStore, type PluginFrameSource } from './plugin-interface-store';

const SOURCE: PluginFrameSource = {
  key: 'helper:background',
  pluginIdentifier: 'helper',
  pluginName: 'Helper',
  panelIdentifier: '',
  title: 'Helper',
  url: '/plugin-files/helper/@overdrive/background.html',
};

function pluginInterface(permissions: Permission[]): UserInterface {
  return {
    pluginIdentifier: 'helper',
    pluginName: 'Helper',
    styles: [],
    statusBarItems: [],
    commands: [],
    background: SOURCE.url,
    panels: [],
    permissions,
  };
}

/** Lets the host read a message and answer it. */
async function settle(): Promise<void> {
  await new Promise((resolve) => setTimeout(resolve));
}

describe('PluginHost', () => {
  let element: HTMLIFrameElement;
  let posted: Record<string, unknown>[];

  beforeEach(() => {
    TestBed.resetTestingModule();
    // The real store loads the tasks from the backend.
    TestBed.configureTestingModule({
      providers: [{ provide: TasksStore, useValue: { selectedTask: signal(undefined) } }],
    });
    // The real store loads the interface of the plugins from the backend.
    vi.spyOn(PluginInterfaceStore.prototype, 'refresh').mockResolvedValue();
    element = document.createElement('iframe');
    document.body.append(element);
    posted = [];
    vi.spyOn(element.contentWindow!, 'postMessage').mockImplementation((message: unknown) => {
      posted.push(message as Record<string, unknown>);
    });
  });

  afterEach(() => {
    element.remove();
    vi.restoreAllMocks();
  });

  function call(source: Window | null, method: string, parameters: Record<string, unknown>): void {
    window.dispatchEvent(
      new MessageEvent('message', {
        source,
        data: { source: 'overdrive-plugin', type: 'call', identifier: 1, method, parameters },
      }),
    );
  }

  function results(): Record<string, unknown>[] {
    return posted.filter((message) => message['type'] === 'result');
  }

  it('ignores the messages of windows it did not attach', async () => {
    TestBed.inject(PluginHost);
    call(element.contentWindow, 'statusBar.set', { identifier: 'count', title: '3' });
    await settle();
    expect(posted).toEqual([]);
  });

  it('refuses a method the plugin has no permission for', async () => {
    const host = TestBed.inject(PluginHost);
    const store = TestBed.inject(PluginInterfaceStore);
    store.interfaces.set([pluginInterface([Permission.PermissionNotifications])]);
    host.attach(element, SOURCE);

    call(element.contentWindow, 'statusBar.set', { identifier: 'count', title: '3' });
    await settle();
    expect(results()[0]['error']).toMatchObject({ kind: 'denied' });
    expect(store.statusBarItems()).toEqual([]);
  });

  it('adds a status bar item whose clicks reach the plugin', async () => {
    const host = TestBed.inject(PluginHost);
    const store = TestBed.inject(PluginInterfaceStore);
    store.interfaces.set([pluginInterface([Permission.PermissionStatusBar])]);
    host.attach(element, SOURCE);

    call(element.contentWindow, 'statusBar.set', { identifier: 'count', title: '3 tasks' });
    await settle();
    expect(results()[0]['error']).toBeUndefined();
    const [item] = store.statusBarItems();
    expect(item.title).toBe('3 tasks');

    item.run();
    expect(posted.at(-1)).toMatchObject({
      type: 'event',
      name: 'statusBar.clicked',
      payload: { identifier: 'count' },
    });
  });

  it('does not let a plugin run the commands of plugins', async () => {
    const host = TestBed.inject(PluginHost);
    TestBed.inject(PluginInterfaceStore).interfaces.set([
      pluginInterface([Permission.PermissionCommands]),
    ]);
    host.attach(element, SOURCE);

    call(element.contentWindow, 'commands.run', { identifier: 'plugin.other.secret' });
    await settle();
    expect(results()[0]['error']).toMatchObject({ kind: 'denied' });
  });

  it('forgets what the background script added once it stops', async () => {
    const host = TestBed.inject(PluginHost);
    const store = TestBed.inject(PluginInterfaceStore);
    store.interfaces.set([pluginInterface([Permission.PermissionStatusBar])]);
    const detach = host.attach(element, SOURCE);
    call(element.contentWindow, 'statusBar.set', { identifier: 'count', title: '3 tasks' });
    await settle();

    detach();
    expect(store.statusBarItems()).toEqual([]);
  });
});

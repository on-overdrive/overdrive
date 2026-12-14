import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { SplitDirection, TerminalRole } from '@backend/domain';
import { paneNode } from './layout-operations';
import { LayoutsStore } from './layouts-store';

describe('LayoutsStore, with a pane in full screen', () => {
  let store: LayoutsStore;
  let shell: string;

  beforeEach(async () => {
    // The layouts are saved after a delay, which no test waits for.
    vi.useFakeTimers();
    store = TestBed.inject(LayoutsStore);
    vi.spyOn(store, 'load').mockResolvedValue();
    await store.openTab('task', 'Agent', paneNode('agent', TerminalRole.TerminalRoleAgent));
    shell = store.split('task', 'agent', SplitDirection.SplitDirectionHorizontal);
    store.toggleFullScreen('task', 'agent');
  });

  afterEach(() => vi.useRealTimers());

  it('covers the others until toggled again, and takes the focus', () => {
    expect(store.fullScreenPane('task')).toBe('agent');
    expect(store.focusedPane()['task']).toBe('agent');
    store.toggleFullScreen('task', 'agent');
    expect(store.fullScreenPane('task')).toBe('');
  });

  it('shows a covered pane again when it gets the focus', () => {
    store.focusSibling('task', 1);
    expect(store.focusedPane()['task']).toBe(shell);
    expect(store.fullScreenPane('task')).toBe('');
  });

  it('shows the pane of a new split', () => {
    store.split('task', 'agent', SplitDirection.SplitDirectionVertical);
    expect(store.fullScreenPane('task')).toBe('');
  });

  it('keeps it while another tab is on screen', async () => {
    const tabId = store.layouts()['task'].activeTabId;
    await store.openTab('task', 'Shell', paneNode('other', TerminalRole.TerminalRoleShell));
    expect(store.fullScreenPane('task')).toBe('');
    store.selectTab('task', tabId);
    expect(store.fullScreenPane('task')).toBe('agent');
    expect(store.focusedPane()['task']).toBe('agent');
  });

  it('is not in full screen any more once alone, nor after a later split', () => {
    store.close('task', shell);
    expect(store.fullScreenPane('task')).toBe('');
    store.split('task', 'agent', SplitDirection.SplitDirectionHorizontal);
    expect(store.fullScreenPane('task')).toBe('');
  });
});

describe('LayoutsStore, reading a layout', () => {
  it('reads it once for the callers asking together', async () => {
    const store = TestBed.inject(LayoutsStore);
    vi.stubGlobal('_wails', {});
    const reload = vi.spyOn(store, 'reload').mockResolvedValue();
    await Promise.all([store.load('task'), store.load('task')]);
    expect(reload).toHaveBeenCalledTimes(1);
    vi.unstubAllGlobals();
  });
});

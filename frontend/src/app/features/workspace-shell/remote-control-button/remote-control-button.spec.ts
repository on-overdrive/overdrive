import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { LayoutNodeKind, TaskStatus, TerminalRole } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { RemoteControlStore } from '@core/workspace/remote-control-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { ChatPreferenceStore } from '@features/chat/chat-preference-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { RemoteControlButton } from './remote-control-button';

describe('RemoteControlButton', () => {
  const page = signal('');

  beforeEach(() => {
    vi.useFakeTimers();
    page.set('');
    const pane = {
      kind: LayoutNodeKind.LayoutNodeKindPane,
      paneId: 'terminal',
      role: TerminalRole.TerminalRoleAgent,
      providerIdentifier: 'claude-code',
    };
    TestBed.configureTestingModule({
      providers: [
        { provide: TasksStore, useValue: { selectedTask: () => ({ id: 'task' }) } },
        {
          provide: LayoutsStore,
          useValue: { activeRoot: () => pane, focusedPane: () => ({ task: 'terminal' }) },
        },
        { provide: TerminalStatesStore, useValue: { stateOf: () => ({ running: true }) } },
        {
          provide: AgentStatusesStore,
          useValue: { statusOf: () => TaskStatus.TaskStatusIdle },
        },
        {
          provide: RemoteControlStore,
          useValue: { pageOf: () => page(), switchOn: () => Promise.resolve() },
        },
      ],
    });
    TestBed.inject(ChatPreferenceStore).setShowsChat('terminal', true);
  });
  afterEach(() => vi.useRealTimers());

  async function press(): Promise<void> {
    const fixture = TestBed.createComponent(RemoteControlButton);
    fixture.detectChanges();
    (fixture.nativeElement as HTMLElement).querySelector('button')!.click();
    await vi.advanceTimersByTimeAsync(1000);
  }

  it('stays in the chat, without a word once remote control is on', async () => {
    await press();
    page.set('https://claude.ai/code/session');
    await vi.advanceTimersByTimeAsync(9000);
    expect(TestBed.inject(ChatPreferenceStore).showsTerminal('terminal')).toBe(false);
    expect(TestBed.inject(ToastStore).toasts()).toEqual([]);
  });

  it('offers the terminal when remote control does not come on', async () => {
    await press();
    await vi.advanceTimersByTimeAsync(9000);
    const chat = TestBed.inject(ChatPreferenceStore);
    expect(chat.showsTerminal('terminal')).toBe(false);
    TestBed.inject(ToastStore).toasts()[0].action!.run();
    expect(chat.showsTerminal('terminal')).toBe(true);
  });
});

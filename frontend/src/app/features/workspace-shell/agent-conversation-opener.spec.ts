import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { ChatPreferenceStore } from '@features/chat/chat-preference-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { agentTerminalId } from '@features/layout/terminal-states-store';
import { AgentConversationOpener } from './agent-conversation-opener';

describe('AgentConversationOpener', () => {
  const layouts = { load: vi.fn(() => Promise.resolve()), reveal: vi.fn(() => true) };
  let opener: AgentConversationOpener;
  let panels: PanelsStore;
  const shown = () => TestBed.inject(SelectionStore).taskId();
  const showsTerminal = (taskId: string) =>
    TestBed.inject(ChatPreferenceStore).showsTerminal(agentTerminalId(taskId));

  beforeEach(() => {
    vi.clearAllMocks();
    TestBed.configureTestingModule({ providers: [{ provide: LayoutsStore, useValue: layouts }] });
    opener = TestBed.inject(AgentConversationOpener);
    panels = TestBed.inject(PanelsStore);
    panels.factoryEnabled.set(true);
    panels.toggleFactory();
  });

  it('leaves the factory for the agent of the task, in place of what its task showed', async () => {
    expect(panels.factoryOpen()).toBe(true);
    opener.open('second');
    expect(shown()).toBe('second');
    expect(panels.factoryOpen()).toBe(false);
    await vi.waitFor(() =>
      expect(layouts.reveal).toHaveBeenCalledExactlyOnceWith('second', agentTerminalId('second')),
    );
    expect(showsTerminal('second')).toBe(false);
  });

  it('shows the terminal of that agent alone when its chat is not enough', () => {
    opener.openTerminal('second');
    expect(shown()).toBe('second');
    expect(showsTerminal('second')).toBe(true);
    expect(showsTerminal('first')).toBe(false);
  });
});

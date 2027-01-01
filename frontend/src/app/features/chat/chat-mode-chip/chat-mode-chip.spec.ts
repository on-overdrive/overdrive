import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { AgentModeStore } from '../agent-mode-store';
import { ChatModeChip } from './chat-mode-chip';

const MODES = [
  { identifier: 'default', label: 'Default', description: '', arguments: [], dangerous: false },
  { identifier: 'plan', label: 'Plan', description: '', arguments: [], dangerous: false },
];

async function chipOf(options: { provider?: string; working?: boolean; confirmed?: boolean }) {
  const mode = signal('default');
  const switched: string[] = [];
  const ask = vi.fn(() => Promise.resolve(options.confirmed ?? false));
  TestBed.configureTestingModule({
    providers: [
      { provide: ConfirmationStore, useValue: { ask } },
      {
        provide: AgentModeStore,
        useValue: {
          modesOf: (provider: string) => (provider === 'claude-code' ? MODES : []),
          modeOf: () => mode(),
          isRestarting: () => false,
          watch: () => undefined,
          switchTo: (_task: string, _terminal: string, _provider: string, next: string) => {
            switched.push(next);
            return Promise.resolve();
          },
        },
      },
    ],
  });
  const fixture = TestBed.createComponent(ChatModeChip);
  fixture.componentRef.setInput('taskId', 'task');
  fixture.componentRef.setInput('terminalId', 'task:agent');
  fixture.componentRef.setInput('provider', options.provider ?? 'claude-code');
  fixture.componentRef.setInput('running', true);
  fixture.componentRef.setInput('working', options.working ?? false);
  await fixture.whenStable();
  const button = (fixture.nativeElement as HTMLElement).querySelector('button');
  const choose = async (label: string): Promise<void> => {
    button?.click();
    const items = TestBed.inject(ContextMenuStore).menu()?.items ?? [];
    items.find((item) => item.label === label)?.run?.();
    await fixture.whenStable();
  };
  return { button, choose, switched, ask };
}

describe('ChatModeChip', () => {
  it('switches the mode of an agent at rest', async () => {
    const { button, choose, switched, ask } = await chipOf({});
    expect(button?.textContent).toContain('Default');
    await choose('Default');
    expect(switched).toEqual([]);
    await choose('Plan');
    expect(switched).toEqual(['plan']);
    expect(ask).not.toHaveBeenCalled();
  });

  it('asks before stopping a turn', async () => {
    const { choose, switched, ask } = await chipOf({ working: true });
    await choose('Plan');
    expect(ask).toHaveBeenCalledOnce();
    expect(switched).toEqual([]);
  });

  it('hides for an agent without modes', async () => {
    const { button } = await chipOf({ provider: 'pi' });
    expect(button).toBeNull();
  });
});

import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { ChatAwaitedAnswer } from './chat-awaited-answer';

async function show(inputs: Record<string, unknown>) {
  const fixture = TestBed.createComponent(ChatAwaitedAnswer);
  for (const [name, value] of Object.entries(inputs)) {
    fixture.componentRef.setInput(name, value);
  }
  const emitted: string[] = [];
  fixture.componentInstance.trusted.subscribe(() => emitted.push('trusted'));
  fixture.componentInstance.interrupted.subscribe(() => emitted.push('interrupted'));
  fixture.componentInstance.terminalRequested.subscribe(() => emitted.push('terminal'));
  await fixture.whenStable();
  const host = fixture.nativeElement as HTMLElement;
  return { host, emitted, buttons: [...host.querySelectorAll('button')] };
}

const REQUEST = {
  id: 'request',
  kind: 'permission',
  tool: { name: 'Bash', summary: 'ls', diff: '', input: '' },
};

describe('ChatAwaitedAnswer', () => {
  it('never sends the user of a bot to a terminal', async () => {
    const menu = { question: '', options: [{ label: 'Yes', detail: '' }], selected: 0 };
    for (const inputs of [
      { asksForTrust: true, waitingInTerminal: true },
      { waitingInTerminal: true },
      { terminalMenu: menu },
      { requests: [REQUEST] },
    ]) {
      const { host } = await show({ ...inputs, hasTerminal: false });
      expect(host.querySelector('button')).not.toBeNull();
      expect(host.textContent).not.toContain('terminal');
    }
  });

  it('answers a permission of the terminal in the chat, even while the agent waits', async () => {
    const menu = {
      question: 'Allow api.github.com in the sandbox?',
      options: ['always', 'this session', 'deny'].map((label) => ({ label, detail: '' })),
      selected: 0,
      asksPermission: true,
    };
    const { host, buttons } = await show({ terminalMenu: menu, waitingInTerminal: true });
    expect(buttons).toHaveLength(3);
    expect(host.textContent).not.toContain('terminal');
  });

  it('trusts the folder of the agent from the chat', async () => {
    const { buttons, emitted } = await show({ asksForTrust: true, hasTerminal: false });
    expect(buttons).toHaveLength(1);
    buttons[0].click();
    expect(emitted).toEqual(['trusted']);
  });

  it('gives up a question it cannot show without a terminal, and opens the one there is', async () => {
    const bot = await show({ waitingInTerminal: true, hasTerminal: false });
    bot.buttons[0].click();
    expect(bot.emitted).toEqual(['interrupted']);
    const agent = await show({ waitingInTerminal: true });
    agent.buttons[0].click();
    expect(agent.emitted).toEqual(['terminal']);
  });

  it('asks for a command outside the sandbox in the chat, not in the terminal', async () => {
    const exit = { id: 'exit', command: 'docker ps', directory: '.', reason: '' };
    const { host } = await show({ sandboxExits: [exit], waitingInTerminal: true });
    expect(host.querySelector('pre')!.textContent).toBe('docker ps');
    expect(host.textContent).not.toContain('terminal');
  });
});

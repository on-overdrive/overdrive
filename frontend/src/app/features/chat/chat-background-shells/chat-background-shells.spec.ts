import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { setTransport } from '@wailsio/runtime';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ChatBackgroundShells } from './chat-background-shells';

describe('ChatBackgroundShells', () => {
  let fixture: ComponentFixture<ChatBackgroundShells>;
  const page = () => fixture.nativeElement as HTMLElement;

  async function click(selector: string): Promise<void> {
    page().querySelector<HTMLElement>(selector)!.click();
    await fixture.whenStable();
  }

  beforeEach(async () => {
    fixture = TestBed.createComponent(ChatBackgroundShells);
    fixture.componentRef.setInput('terminalId', 'task:agent');
    fixture.componentRef.setInput('shells', [{ id: 'b1', command: 'Start the server' }]);
    await fixture.whenStable();
    await click('.pill');
  });

  afterEach(() => {
    fixture.destroy();
    setTransport(null);
  });

  it('closes with Escape wherever the focus is, and takes the key only while open', async () => {
    const escape = async () => {
      const event = new KeyboardEvent('keydown', {
        key: 'Escape',
        bubbles: true,
        cancelable: true,
      });
      document.body.dispatchEvent(event);
      await fixture.whenStable();
      return event.defaultPrevented;
    };
    expect(await escape()).toBe(true);
    expect(page().querySelector('.panel')).toBeNull();
    expect(await escape()).toBe(false);
  });

  it('shows the command and the output of a shell', async () => {
    const call = vi.fn().mockResolvedValue({
      script: 'npm run dev',
      startedAt: new Date().toISOString(),
      output: 'ready on port 4200',
    });
    setTransport({ call });
    await click('.row');
    await vi.waitFor(() =>
      expect(page().querySelector('.output')?.textContent).toBe('ready on port 4200'),
    );
    expect(JSON.stringify(call.mock.calls[0])).toContain('["task:agent","b1"]');
    expect(page().querySelector('.script')?.textContent).toBe('npm run dev');
  });

  it('stops a shell, and offers it again when that fails', async () => {
    let refuse: (error: Error) => void = () => undefined;
    const call = vi.fn(() => new Promise<never>((_, reject) => (refuse = reject)));
    setTransport({ call });
    await click('app-icon-button button');
    expect(JSON.stringify(call.mock.calls[0])).toContain('["task:agent","b1"]');
    expect(page().querySelector('app-icon-button button')).toBeNull();

    refuse(new Error('refused'));
    await vi.waitFor(() => expect(page().querySelector('app-icon-button button')).not.toBeNull());
  });
});

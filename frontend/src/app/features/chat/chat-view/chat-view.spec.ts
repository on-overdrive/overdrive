import { signal } from '@angular/core';
import { By } from '@angular/platform-browser';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { setTransport } from '@wailsio/runtime';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ChatComposer } from '../chat-composer/chat-composer';
import { ChatView } from './chat-view';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { BackgroundShellsStore } from '@core/workspace/background-shells-store';

describe('ChatView', () => {
  let terminal: HTMLTextAreaElement;
  let fixture: ComponentFixture<ChatView>;

  beforeEach(() => {
    // Out of the window of the application, the chat calls no backend.
    vi.stubGlobal('_wails', undefined);
    TestBed.configureTestingModule({
      providers: [
        {
          provide: AgentStatusesStore,
          useValue: { load: () => Promise.resolve(), statusOf: () => undefined },
        },
        { provide: BackgroundShellsStore, useValue: { ofTerminal: () => [], shells: signal([]) } },
      ],
    });
    TestBed.overrideComponent(ChatComposer, {
      set: { imports: [], template: '<textarea #field [disabled]="disabled()"></textarea>' },
    });
    // The terminal of the pane beside the chat, where the user was typing.
    terminal = document.body.appendChild(document.createElement('textarea'));
    terminal.focus();
    fixture = TestBed.createComponent(ChatView);
    document.body.append(fixture.nativeElement);
    fixture.componentRef.setInput('taskId', 'task');
    fixture.componentRef.setInput('terminalId', 'task:agent');
    fixture.componentRef.setInput('running', true);
  });

  afterEach(() => {
    fixture.destroy();
    terminal.remove();
    vi.unstubAllGlobals();
    setTransport(null);
  });

  const field = () => (fixture.nativeElement as HTMLElement).querySelector('textarea');

  it('takes the keyboard from the terminal beside it when its pane gets the focus', async () => {
    await fixture.whenStable();
    expect(document.activeElement).toBe(terminal);

    fixture.componentRef.setInput('focused', true);
    await fixture.whenStable();
    expect(document.activeElement).toBe(field());
  });

  it('takes the keyboard once the agent runs', async () => {
    fixture.componentRef.setInput('running', false);
    fixture.componentRef.setInput('focused', true);
    await fixture.whenStable();
    expect(document.activeElement).toBe(terminal);

    fixture.componentRef.setInput('running', true);
    await fixture.whenStable();
    expect(document.activeElement).toBe(field());
  });

  it('leaves the focus on what the user clicked in the chat', async () => {
    await fixture.whenStable();
    const answer = (fixture.nativeElement as HTMLElement).appendChild(
      document.createElement('input'),
    );
    answer.focus();
    fixture.componentRef.setInput('focused', true);
    await fixture.whenStable();
    expect(document.activeElement).toBe(answer);
  });

  it('gives back the message of an agent that stopped without reading it', async () => {
    setTransport({ call: () => Promise.resolve(null) });
    await fixture.whenStable();
    fixture.debugElement
      .query(By.directive(ChatComposer))
      .componentInstance.sent.emit('review this');
    await fixture.whenStable();
    expect(fixture.nativeElement.querySelector('.sending-label')).not.toBeNull();

    fixture.componentRef.setInput('running', false);
    await fixture.whenStable();
    expect(field()?.value).toBe('review this');
    expect(fixture.nativeElement.querySelector('.sending-label')).toBeNull();
  });

  describe('search', () => {
    const searchBar = () => fixture.nativeElement.querySelector('app-chat-search-bar');
    const pressSearch = async (target: Element) => {
      target.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'f', ctrlKey: true, bubbles: true, cancelable: true }),
      );
      await fixture.whenStable();
    };

    it('opens with Ctrl+F in the chat, and gives the keyboard back once closed', async () => {
      await fixture.whenStable();
      await pressSearch(field()!);
      expect(searchBar()?.contains(document.activeElement)).toBe(true);

      document.activeElement!.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }),
      );
      await fixture.whenStable();
      expect(searchBar()).toBeNull();
      expect(document.activeElement).toBe(field());
    });

    it('opens when nothing has the focus, only in the focused pane', async () => {
      await fixture.whenStable();
      await pressSearch(document.body);
      expect(searchBar()).toBeNull();

      fixture.componentRef.setInput('focused', true);
      await fixture.whenStable();
      await pressSearch(document.body);
      expect(searchBar()).not.toBeNull();
    });

    it('leaves Ctrl+F to the terminal beside it', async () => {
      fixture.componentRef.setInput('focused', true);
      await fixture.whenStable();
      await pressSearch(terminal);
      expect(searchBar()).toBeNull();
    });
  });
});

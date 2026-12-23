import { signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Owner } from '@backend/features/workflows';
import { ChatDraftStore } from '@features/chat/chat-draft-store';
import { FactoryStore } from '@features/factory/factory-store';
import type { FactoryTask } from '@features/factory/factory-task';
import { InstructionsStore } from '@features/factory/instructions-store';
import { FactoryComposer } from './factory-composer';

const entry = (id: string, title: string) =>
  ({
    task: { id, title, worktreePath: `/work/${id}`, providerIdentifier: 'claude-code' },
    owner: Owner.OwnerAgent,
    stage: { name: 'Review' },
    look: { icon: 'play', color: 'red', label: 'Working' },
  }) as FactoryTask;
const login = entry('1', 'Fix login');
const theme = entry('2', 'Light theme');

describe('FactoryComposer', () => {
  const selected = signal<FactoryTask | undefined>(undefined);
  const instructions = { sending: signal(false), send: vi.fn() };
  let fixture: ComponentFixture<FactoryComposer>;
  const element = () => fixture.nativeElement as HTMLElement;
  const field = () => element().querySelector('textarea')!;

  beforeEach(async () => {
    vi.stubGlobal('_wails', undefined);
    // The test environment scrolls nothing.
    Element.prototype.scrollIntoView ??= vi.fn();
    selected.set(undefined);
    instructions.send.mockReset().mockResolvedValue([]);
    TestBed.configureTestingModule({
      providers: [
        { provide: FactoryStore, useValue: { tasks: signal([login, theme]), selected } },
        { provide: InstructionsStore, useValue: instructions },
      ],
    });
    await create();
  });

  afterEach(() => {
    fixture.destroy();
    vi.unstubAllGlobals();
  });

  async function create(): Promise<void> {
    fixture = TestBed.createComponent(FactoryComposer);
    await fixture.whenStable();
  }

  async function type(text: string): Promise<void> {
    field().value = text;
    field().setSelectionRange(text.length, text.length);
    field().dispatchEvent(new Event('input'));
    await fixture.whenStable();
  }

  async function press(key: string): Promise<void> {
    field().dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
    await fixture.whenStable();
  }

  const options = () =>
    [...element().querySelectorAll('.suggestions .label')].map((label) => label.textContent);

  it('completes a mention with the keyboard, then sends to its agent', async () => {
    await type('@');
    expect(options()).toEqual(['Fix login', 'Light theme']);
    await press('ArrowDown');
    await press('Enter');
    expect(field().value).toBe('@light-theme ');
    expect(instructions.send).not.toHaveBeenCalled();
    await type('@light-theme rebase it');
    await press('Enter');
    expect(instructions.send).toHaveBeenCalledExactlyOnceWith([theme.task], 'rebase it');
    expect(field().value).toBe('');
  });

  it('writes to the chosen task without a mention, and keeps the text without either', async () => {
    await type('rebase it');
    await press('Enter');
    expect(instructions.send).not.toHaveBeenCalled();
    selected.set(login);
    await fixture.whenStable();
    expect(field().value).toBe('rebase it');
    await press('Enter');
    expect(instructions.send).toHaveBeenCalledExactlyOnceWith([login.task], 'rebase it');
  });

  it('gives the message back for the agents that did not get it', async () => {
    instructions.send.mockResolvedValue([login.task]);
    await type('@fix-login @light-theme rebase it');
    await press('Enter');
    await vi.waitFor(() => expect(field().value).toBe('@fix-login rebase it'));
  });

  it('gives a message without words back', async () => {
    await type('@fix-login ');
    await press('Enter');
    await vi.waitFor(() => expect(field().value.trim()).toBe('@fix-login'));
    expect(instructions.send).not.toHaveBeenCalled();
  });

  it('sends the images pasted for the message', async () => {
    fixture.destroy();
    TestBed.inject(ChatDraftStore).keep('factory', {
      text: 'look',
      attachments: [{ preview: 'blob:1', path: '/images/1.png' }],
    });
    selected.set(login);
    await create();
    expect(element().querySelector('app-chat-attachments img')).not.toBeNull();
    await press('Enter');
    expect(instructions.send).toHaveBeenCalledExactlyOnceWith([login.task], 'look /images/1.png');
  });

  it('has the tools of the agent only when there is one', async () => {
    const chip = () => element().querySelector('app-chat-model-chip');
    expect(chip()).toBeNull();
    await type('@fix-login hello');
    expect(chip()).not.toBeNull();
    await type('@fix-login @light-theme hello');
    expect(chip()).toBeNull();
  });
});

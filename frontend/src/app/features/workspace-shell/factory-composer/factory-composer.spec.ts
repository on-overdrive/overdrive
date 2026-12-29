import { signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Owner } from '@backend/features/workflows';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { DictationStore } from '@core/dictation/dictation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ChatDraftStore } from '@features/chat/chat-draft-store';
import { FactoryStore } from '@features/factory/factory-store';
import type { FactoryTask } from '@features/factory/factory-task';
import { FactoryViewStore } from '@features/factory/factory-view-store';
import { InstructionsStore } from '@features/factory/instructions-store';
import {
  WorkflowAssistantStore,
  type WorkflowAnswer,
} from '@features/factory/workflow-assistant-store';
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
  const workflow = signal({ id: 'simple', name: 'Simple' });
  const showTask = vi.fn();
  const assistant = {
    pending: signal(false),
    answer: signal<WorkflowAnswer | undefined>(undefined),
    agentName: () => 'Claude Code',
    ask: vi.fn(),
    stop: vi.fn(),
    undo: vi.fn(),
    dismissed: signal(false),
    discard: vi.fn(),
    applyProposal: vi.fn(),
  };
  let fixture: ComponentFixture<FactoryComposer>;
  const element = () => fixture.nativeElement as HTMLElement;
  const field = () => element().querySelector('textarea')!;

  beforeEach(async () => {
    localStorage.clear();
    showTask.mockReset();
    vi.stubGlobal('_wails', undefined);
    // The test environment scrolls nothing.
    Element.prototype.scrollIntoView ??= vi.fn();
    selected.set(undefined);
    instructions.send.mockReset().mockResolvedValue([]);
    assistant.ask.mockReset().mockResolvedValue(true);
    assistant.answer.set(undefined);
    TestBed.configureTestingModule({
      providers: [
        {
          provide: FactoryStore,
          useValue: {
            tasks: signal([login, theme]),
            selected,
            workflow,
            editing: signal(false),
            showTask,
          },
        },
        { provide: WorkflowAssistantStore, useValue: assistant },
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
    expect(options()).toEqual(['This workflow', 'Fix login', 'Light theme']);
    await press('ArrowDown');
    await press('ArrowDown');
    await press('Enter');
    expect(field().value).toBe('@light-theme ');
    expect(instructions.send).not.toHaveBeenCalled();
    await type('@light-theme rebase it');
    await press('Enter');
    expect(instructions.send).toHaveBeenCalledExactlyOnceWith(
      [theme.task],
      'rebase it',
      expect.anything(),
    );
    expect(field().value).toBe('');
  });

  it('writes to the chosen task without a mention', async () => {
    selected.set(login);
    await fixture.whenStable();
    await type('rebase it');
    await press('Enter');
    expect(instructions.send).toHaveBeenCalledExactlyOnceWith(
      [login.task],
      'rebase it',
      expect.anything(),
    );
    expect(assistant.ask).not.toHaveBeenCalled();
  });

  it('asks to change the workflow without a task, or with its mention', async () => {
    await type('add a stage for the tests');
    await press('Enter');
    expect(assistant.ask).toHaveBeenLastCalledWith('add a stage for the tests');
    selected.set(login);
    await type('@fac');
    expect(options()).toEqual(['This workflow']);
    await type('@factory: improve it');
    await press('Enter');
    expect(assistant.ask).toHaveBeenLastCalledWith('improve it');
    expect(instructions.send).not.toHaveBeenCalled();
  });

  it('offers the model and the mode for the workflow alone, and the microphone', async () => {
    const chips = () => [...element().querySelectorAll<HTMLButtonElement>('.chip')];
    expect(chips().map((chip) => chip.querySelector('span')!.textContent)).toEqual([
      'Default model',
      'Auto',
    ]);
    chips()[1].click();
    const [, plan] = TestBed.inject(ContextMenuStore).menu()!.items;
    plan.run!();
    await fixture.whenStable();
    expect(chips()[1].querySelector('span')!.textContent).toBe('Plan');
    selected.set(login);
    await fixture.whenStable();
    expect(element().querySelector('app-factory-assistant-chips')).toBeNull();
  });

  it('offers to turn dictation on when it is off, without listening', async () => {
    const dictation = TestBed.inject(DictationStore);
    dictation.setEnabled(false);
    await fixture.whenStable();
    element().querySelector<HTMLButtonElement>('app-chat-dictation-button button')!.click();
    await vi.waitFor(() => expect(TestBed.inject(ToastStore).toasts()).toHaveLength(1));
    expect(dictation.enabled()).toBe(false);
    TestBed.inject(ToastStore).toasts()[0].action!.run();
    expect(dictation.enabled()).toBe(true);
  });

  it('leads to the answer of the agent written to', async () => {
    selected.set(login);
    await fixture.whenStable();
    await type('rebase it');
    await press('Enter');
    instructions.send.mock.lastCall![2].run();
    expect(showTask).toHaveBeenCalledExactlyOnceWith(login);
    expect(TestBed.inject(FactoryViewStore).agentChatShown()).toBe(true);
  });

  it('gives a request the agent did not answer back', async () => {
    assistant.ask.mockResolvedValue(false);
    await type('improve it');
    await press('Enter');
    await vi.waitFor(() => expect(field().value.trim()).toBe('improve it'));
  });

  it('shows what changed, with a way back only when something did', async () => {
    const undo = () =>
      [...element().querySelectorAll<HTMLButtonElement>('app-factory-answer .button')][0];
    assistant.answer.set({
      workflowId: 'simple',
      exchangesBefore: 0,
      explanation: 'It looks fine.',
    });
    await fixture.whenStable();
    expect(element().querySelector('app-factory-answer')!.textContent).toContain('looks fine');
    expect(undo()).toBeUndefined();
    const before = {} as WorkflowAnswer['before'];
    assistant.answer.set({
      workflowId: 'simple',
      exchangesBefore: 0,
      explanation: 'Added tests.',
      before,
    });
    await fixture.whenStable();
    undo().click();
    expect(assistant.undo).toHaveBeenCalledOnce();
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
    expect(instructions.send).toHaveBeenCalledExactlyOnceWith(
      [login.task],
      'look /images/1.png',
      expect.anything(),
    );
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

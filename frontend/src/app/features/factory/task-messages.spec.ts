import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Task } from '@backend/domain';
import { InstructionsStore } from './instructions-store';
import { TaskMessage } from './task-message/task-message';
import { TaskMessages } from './task-messages';

const login = { id: '1', title: 'Fix login' } as Task;
const theme = { id: '2', title: 'Light theme' } as Task;

describe('the messages to the agent of a task', () => {
  const send = vi.fn<(tasks: readonly Task[], message: string) => Promise<Task[]>>();
  let fixture: ComponentFixture<TaskMessage>;
  let messages: TaskMessages;
  const host = () => fixture.nativeElement as HTMLElement;
  const field = () => host().querySelector('textarea')!;

  beforeEach(async () => {
    send.mockReset().mockResolvedValue([]);
    TestBed.configureTestingModule({
      providers: [{ provide: InstructionsStore, useValue: { send } }],
    });
    messages = TestBed.inject(TaskMessages);
    fixture = TestBed.createComponent(TaskMessage);
    await show(login);
  });

  async function show(task: Task): Promise<void> {
    fixture.componentRef.setInput('task', task);
    fixture.componentRef.setInput('placeholder', 'Answer the agent…');
    await fixture.whenStable();
  }
  async function type(text: string): Promise<void> {
    field().value = text;
    field().dispatchEvent(new Event('input'));
    await fixture.whenStable();
  }
  async function press(options: KeyboardEventInit = {}): Promise<KeyboardEvent> {
    const event = new KeyboardEvent('keydown', { key: 'Enter', cancelable: true, ...options });
    field().dispatchEvent(event);
    await fixture.whenStable();
    return event;
  }

  it('sends to the agent of the task on Enter, then empties the field', async () => {
    await type(' Round down ');
    await press();
    expect(send).toHaveBeenCalledExactlyOnceWith([login], 'Round down');
    await vi.waitFor(async () => {
      await fixture.whenStable();
      expect(field().value).toBe('');
    });
  });

  it('sends nothing without words, on a line break, nor while a word is composed', async () => {
    await type('  ');
    await press();
    expect(host().querySelector<HTMLButtonElement>('.send')!.disabled).toBe(true);
    await type('Round');
    expect((await press({ shiftKey: true })).defaultPrevented).toBe(false);
    await press({ isComposing: true });
    expect(send).not.toHaveBeenCalled();
  });

  it('keeps the message when the agent did not get it', async () => {
    send.mockResolvedValue([login]);
    await type('Round down');
    await press();
    await vi.waitFor(() => expect(messages.isSending('1')).toBe(false));
    await fixture.whenStable();
    expect(field().value).toBe('Round down');
  });

  it('keeps the draft of each task when another one shows', async () => {
    await type('Round down');
    await show(theme);
    expect(field().value).toBe('');
    await type('Darker');
    await show(login);
    expect(field().value).toBe('Round down');
    expect(messages.draftOf('2')).toBe('Darker');
  });

  it('sends once, to its own task, even when another one shows meanwhile', async () => {
    let finish = (_: Task[]): void => undefined;
    send.mockReturnValue(new Promise((resolve) => (finish = resolve)));
    await type('Round down');
    await press();
    await press();
    await show(theme);
    await type('Darker');
    finish([]);
    await vi.waitFor(() => expect(messages.draftOf('1')).toBe(''));
    expect(send).toHaveBeenCalledExactlyOnceWith([login], 'Round down');
    expect(field().value).toBe('Darker');
  });
});

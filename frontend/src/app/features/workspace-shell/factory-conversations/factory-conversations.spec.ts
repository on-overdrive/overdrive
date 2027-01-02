import { Component, input, output, signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workflow } from '@backend/features/workflows';
import { ChatView } from '@features/chat/chat-view/chat-view';
import { FactoryStore } from '@features/factory/factory-store';
import type { FactoryTask } from '@features/factory/factory-task';
import { FactoryViewStore } from '@features/factory/factory-view-store';
import { InstructionsStore } from '@features/factory/instructions-store';
import { WorkflowConversations } from '@features/factory/workflow-conversations';
import { ContextUsage } from '@features/task-view/context-usage/context-usage';
import { FactoryComposer } from '../factory-composer/factory-composer';
import { FactoryConversations } from './factory-conversations';

@Component({ selector: 'app-chat-view', template: '' })
class FakeChatView {
  readonly taskId = input('');
  readonly terminalId = input('');
  readonly running = input(false);
  readonly resume = input<(message: string) => Promise<void>>();
  readonly provider = input('');
  readonly worktreePath = input('');
  readonly alone = input(false);
  readonly terminalRequested = output();
  readonly unsupported = output();
}

@Component({ selector: 'app-context-usage', template: '' })
class FakeContextUsage {
  readonly taskId = input('');
  readonly paneId = input('');
}

@Component({ selector: 'app-factory-composer', template: '' })
class FakeComposer {}

const login = { task: { id: '1', title: 'Fix login', worktreePath: '/1' } } as FactoryTask;

describe('FactoryConversations', () => {
  const selected = signal<FactoryTask | undefined>(undefined);
  const editing = signal(false);
  const tell = vi.fn();
  let fixture: ComponentFixture<FactoryConversations>;
  let views: FactoryViewStore;
  const find = (selector: string) => (fixture.nativeElement as HTMLElement).querySelector(selector);
  const chat = () =>
    fixture.debugElement.query((found) => found.name === 'app-chat-view')
      ?.componentInstance as FakeChatView;

  beforeEach(async () => {
    localStorage.clear();
    vi.stubGlobal('_wails', undefined);
    selected.set(undefined);
    editing.set(false);
    TestBed.configureTestingModule({
      providers: [
        {
          provide: FactoryStore,
          useValue: {
            selected,
            editing,
            workflow: signal({ id: 'simple', name: 'Simple' } as Workflow),
            inWorkflow: signal([login]),
          },
        },
        { provide: InstructionsStore, useValue: { tell } },
      ],
    });
    TestBed.overrideComponent(FactoryConversations, {
      remove: { imports: [ChatView, ContextUsage, FactoryComposer] },
      add: { imports: [FakeChatView, FakeComposer, FakeContextUsage] },
    });
    TestBed.inject(WorkflowConversations).add('simple', {
      question: 'add tests',
      explanation: 'Added a stage.',
      outcome: 'dropped',
    });
    views = TestBed.inject(FactoryViewStore);
    fixture = TestBed.createComponent(FactoryConversations);
    await fixture.whenStable();
  });

  it('shows what was said of the workflow in place of the graph', async () => {
    expect(find('app-workflow-conversation')).toBeNull();
    views.view.set('chat');
    await fixture.whenStable();
    const text = find('app-workflow-conversation')!.textContent;
    expect(text).toContain('add tests');
    expect(text).toContain('Added a stage.');
    expect(text).toContain('This change was not kept');
    expect(find('app-factory-composer')).not.toBeNull();
    editing.set(true);
    await fixture.whenStable();
    expect(find('app-workflow-conversation')).toBeNull();
  });

  it('shows the conversation of the chosen task, which has its own field', async () => {
    views.view.set('chat');
    selected.set(login);
    await fixture.whenStable();
    expect(chat().taskId()).toBe('1');
    expect(chat().terminalId()).toBe('1:agent');
    expect(find('app-factory-composer')).toBeNull();
    tell.mockResolvedValueOnce(true).mockResolvedValueOnce(false);
    await chat().resume()!('go on');
    expect(tell).toHaveBeenLastCalledWith('1', 'go on');
    await expect(chat().resume()!('go on')).rejects.toThrow('still here');
  });

  it('hides the field beside the history, without losing it', async () => {
    const field = find('app-factory-composer') as HTMLElement;
    expect(field.hidden).toBe(false);
    views.view.set('history');
    await fixture.whenStable();
    expect(field.hidden).toBe(true);
    views.view.set('graph');
    await fixture.whenStable();
    expect(find('app-factory-composer')).toBe(field);
    expect(field.hidden).toBe(false);
  });

  it('keeps the field when the chat cannot read the agent', async () => {
    views.view.set('chat');
    selected.set(login);
    await fixture.whenStable();
    chat().unsupported.emit();
    await fixture.whenStable();
    expect(find('app-chat-view')).toBeNull();
    expect(find('.unreadable button')).not.toBeNull();
    expect(find('app-factory-composer')).not.toBeNull();
  });
});

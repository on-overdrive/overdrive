import { computed, inject, Injectable, signal } from '@angular/core';
import { FactoryStore } from './factory-store';

/**
 * What the factory shows: the stages of a workflow, what is said about it and its
 * tasks, how it does, or what happened to the tasks of every workflow.
 */
export type FactoryView = 'graph' | 'chat' | 'figures' | 'history';

/** Whether the graph or a conversation shows, and whose. */
@Injectable({ providedIn: 'root' })
export class FactoryViewStore {
  private readonly factory = inject(FactoryStore);

  readonly view = signal<FactoryView>('graph');
  /** Editing needs the graph. */
  readonly chatShown = computed(() => this.view() === 'chat' && !this.factory.editing());
  readonly figuresShown = computed(() => this.view() === 'figures' && !this.factory.editing());
  readonly historyShown = computed(() => this.view() === 'history' && !this.factory.editing());
  /** Whether a page that scrolls takes the place of the graph. */
  readonly pageShown = computed(() => this.figuresShown() || this.historyShown());
  /** The task whose agent keeps no conversation the chat can read. */
  readonly unreadableTaskId = signal('');
  /** Whether the conversation with the agent of the chosen task shows. */
  readonly agentChatShown = computed(() => {
    const taskId = this.factory.selected()?.task.id;
    return this.chatShown() && !!taskId && taskId !== this.unreadableTaskId();
  });
}

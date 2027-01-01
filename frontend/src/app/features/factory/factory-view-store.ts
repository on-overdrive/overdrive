import { computed, inject, Injectable, signal } from '@angular/core';
import { FactoryStore } from './factory-store';

/** What the factory shows of a workflow: its stages, what is said about it and its tasks, or how it does. */
export type FactoryView = 'graph' | 'chat' | 'figures';

/** Whether the graph or a conversation shows, and whose. */
@Injectable({ providedIn: 'root' })
export class FactoryViewStore {
  private readonly factory = inject(FactoryStore);

  readonly view = signal<FactoryView>('graph');
  /** Editing needs the graph. */
  readonly chatShown = computed(() => this.view() === 'chat' && !this.factory.editing());
  readonly figuresShown = computed(() => this.view() === 'figures' && !this.factory.editing());
  /** The task whose agent keeps no conversation the chat can read. */
  readonly unreadableTaskId = signal('');
  /** Whether the conversation with the agent of the chosen task shows. */
  readonly agentChatShown = computed(() => {
    const taskId = this.factory.selected()?.task.id;
    return this.chatShown() && !!taskId && taskId !== this.unreadableTaskId();
  });
}

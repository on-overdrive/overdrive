import { InjectionToken } from '@angular/core';

/** Leaves the factory for the agent of a task, in its own worktree, which other features show. */
export interface AgentConversations {
  /** Shows the conversation with the agent, as a chat or in its terminal. */
  open(taskId: string): void;
  /** Shows the terminal of the agent, for what its chat cannot show. */
  openTerminal(taskId: string): void;
}

export const AGENT_CONVERSATIONS = new InjectionToken<AgentConversations>('AGENT_CONVERSATIONS');

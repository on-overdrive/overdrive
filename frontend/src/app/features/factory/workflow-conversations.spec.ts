import { beforeEach, describe, expect, it } from 'vitest';
import { WorkflowConversations } from './workflow-conversations';

const said = (question: string, outcome: 'answered' | 'proposed' | 'changed') => ({
  question,
  explanation: 'Done.',
  outcome,
});
const outcomes = (conversations: WorkflowConversations) =>
  conversations.of('simple').map(({ outcome }) => outcome);

describe('WorkflowConversations', () => {
  beforeEach(() => localStorage.clear());

  it('comes back after a restart, without the change that waited', () => {
    const conversations = new WorkflowConversations();
    conversations.add('simple', said('rename it', 'changed'));
    conversations.add('simple', said('add tests', 'proposed'));
    conversations.add('simple', said('why?', 'answered'));
    expect(outcomes(new WorkflowConversations())).toEqual(['changed', 'dropped', 'dropped']);
  });

  it('settles the changes proposed, and clears', () => {
    const conversations = new WorkflowConversations();
    conversations.add('simple', said('add tests', 'proposed'));
    conversations.add('simple', said('why?', 'answered'));
    conversations.settle('simple', 0, 'changed');
    expect(outcomes(conversations)).toEqual(['changed', 'answered']);
    conversations.clear('simple');
    expect(outcomes(new WorkflowConversations())).toEqual([]);
  });
});

import { describe, expect, it } from 'vitest';
import { relayedMessage, relayedSummary } from './relayed-message';

describe('relayedMessage', () => {
  it('reads the sender of a message from another agent', () => {
    const message = relayedMessage(
      'A message from the agent of the task "Orders", not from the user, sent through Overdrive:\n\nThe client is ready.\nUse 2.4.0.',
    );
    expect(message).toEqual({
      sender: 'the agent of the task "Orders"',
      origin: 'someone',
      body: 'The client is ready.\nUse 2.4.0.',
    });
    expect(relayedSummary(message!)).toBe('The client is ready.');
  });

  it('reads a report on the team', () => {
    const message = relayedMessage(
      'A message from Overdrive about your team, not from the user:\n\nThe agent ended its turn.',
    );
    expect(message?.origin).toBe('team');
    expect(message?.body).toBe('The agent ended its turn.');
  });

  it('reads what Overdrive tells about an agent sharing the folder', () => {
    const message = relayedMessage(
      'A message from Overdrive about the agents sharing your folder, not from the user:\n\nAnother agent, Codex, works in this folder.',
    );
    expect(message?.origin).toBe('neighbour');
    expect(message?.body).toBe('Another agent, Codex, works in this folder.');
  });

  it('reads a message from Overdrive waking a bot', () => {
    const message = relayedMessage(
      'A message from Overdrive, not from the user:\n\nOverdrive just opened.\n\nReport the CVE.',
    );
    expect(message).toEqual({
      sender: 'Overdrive',
      origin: 'overdrive',
      body: 'Overdrive just opened.\n\nReport the CVE.',
    });
    expect(relayedSummary(message!)).toBe('Overdrive just opened.');
  });

  it('leaves the messages of the user alone', () => {
    expect(relayedMessage('A message from me: fix the login')).toBeUndefined();
  });
});

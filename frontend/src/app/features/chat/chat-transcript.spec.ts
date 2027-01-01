import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ChatTranscript } from './chat-transcript';

describe('ChatTranscript', () => {
  let transcript: ChatTranscript;

  beforeEach(() => {
    vi.stubGlobal('_wails', undefined);
    transcript = new ChatTranscript({
      taskId: () => 'task',
      terminalId: () => 'task:agent',
      busy: () => false,
      changed: () => undefined,
      read: () => undefined,
      unsupported: () => undefined,
      readsRunningCommand: () => false,
      commandChanged: () => undefined,
    });
  });

  afterEach(() => {
    transcript.stop();
    vi.unstubAllGlobals();
  });

  it('shows a sent message until it is taken back', () => {
    const message = transcript.pendingFor('run the tests');
    const command = transcript.pendingFor('/compact');
    transcript.addPending(message);
    transcript.addPending(command);

    expect(message.id).not.toBe(command.id);
    expect(command.command).toBe(true);
    expect(transcript.pending()).toEqual([message, command]);

    transcript.removePending(message);
    expect(transcript.pending()).toEqual([command]);
  });

  it('forgets the sent messages when it starts over with another agent', () => {
    transcript.addPending(transcript.pendingFor('hello'));
    transcript.asksForTrust.set(true);

    transcript.restart();

    expect(transcript.pending()).toEqual([]);
    expect(transcript.asksForTrust()).toBe(false);
  });
});

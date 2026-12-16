import { describe, expect, it } from 'vitest';
import type { Message } from '@backend/features/conversations';
import { remainingPending, type PendingMessage } from './pending-messages';

function pending(id: string, text: string, revision = 'r1'): PendingMessage {
  return { id, text, command: text.startsWith('/'), revision, sentAt: 0 };
}

function message(id: string, role: string, text: string): Message {
  return { id, role, time: '', parts: [{ kind: 'text', text }] };
}

describe('remainingPending', () => {
  it('keeps a message until a new message of the user starts like it', () => {
    const sent = [pending('p1', 'Fix the   login\nredirect')];
    const old = message('m1', 'user', 'Fix the login redirect');
    expect(remainingPending(sent, [old], new Set(['m1']), 'r2')).toEqual(sent);
    const fresh = message('m2', 'queued', 'Fix the login redirect');
    expect(remainingPending(sent, [old, fresh], new Set(['m1']), 'r2')).toEqual([]);
  });

  it('takes one pending message for each new message', () => {
    const sent = [pending('p1', 'continue'), pending('p2', 'continue')];
    const messages = [message('m1', 'user', 'continue')];
    expect(remainingPending(sent, messages, new Set(), 'r2').map((entry) => entry.id)).toEqual([
      'p2',
    ]);
  });

  it('matches a shell command sent with a space after its "!", which the agent trims', () => {
    const sent = [pending('p1', '! git status')];
    expect(remainingPending(sent, [message('m1', 'user', '!git status')], new Set(), 'r2')).toEqual(
      [],
    );
  });

  it('ignores the answers of the agent', () => {
    const sent = [pending('p1', 'hello')];
    expect(remainingPending(sent, [message('a1', 'assistant', 'hello')], new Set(), 'r2')).toEqual(
      sent,
    );
  });

  it('matches a message whose image the agent marked in its text', () => {
    const sent = [
      pending(
        'p1',
        'C:\\Users\\me\\AppData\\pasted-images\\image-0123456789abcdef.png can you run it locally?',
      ),
      pending('p2', 'C:\\Users\\me\\pasted-images\\image-fedcba9876543210.png'),
    ];
    const messages = [
      message('m1', 'user', '[Image #1] can you run it locally?'),
      message('m2', 'user', '[Image #2]'),
    ];
    expect(remainingPending(sent, messages, new Set(), 'r2')).toEqual([]);
  });

  it('matches a message whose image paths the agent attached', () => {
    const sent = [pending('p1', 'Look at this /tmp/pasted-images/image-0123456789abcdef.png')];
    expect(
      remainingPending(sent, [message('m1', 'user', 'Look at this')], new Set(), 'r2'),
    ).toEqual([]);
  });

  it('takes a command once the transcript changed', () => {
    const sent = [pending('p1', '/clear')];
    expect(remainingPending(sent, [], new Set(), 'r1')).toEqual(sent);
    expect(remainingPending(sent, [], new Set(), 'r2')).toEqual([]);
  });
});

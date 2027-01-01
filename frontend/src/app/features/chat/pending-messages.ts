import type { Message } from '@backend/features/conversations';
import { extractPastedImages } from './pasted-images';

/** The role of a message sent from the chat that the transcript does not hold yet. */
export const ROLE_SENDING = 'sending';

/** The role of a shell command of the user that still runs. */
export const ROLE_RUNNING = 'running';

/**
 * A message the chat shows as soon as it is sent, until the agent writes it
 * to its transcript, which takes from a moment to a few seconds.
 */
export interface PendingMessage {
  id: string;
  text: string;
  /** A slash command, which the transcript keeps as a notice or not at all. */
  command: boolean;
  /** The transcript's revision when it was sent. */
  revision: string;
  sentAt: number;
}

/** The roles of the messages the transcript keeps for what the user sent. */
const SENT_ROLES = new Set(['user', 'queued', 'notice']);

/** How much of the beginning of a message identifies it in the transcript. */
const IDENTIFYING_LENGTH = 60;

/**
 * Collapses the spaces of a text, as the transcript may keep them otherwise:
 * a shell command keeps none after its "!", as the agent trims it.
 */
function normalized(text: string): string {
  return text.replace(/\s+/g, ' ').trim().replace(/^! /, '!');
}

/** The marks an agent leaves in the text where it attached an image. */
const IMAGE_MARK = /\[Image #\d+\]/g;

/**
 * The words of a message of the transcript, without the marks of its images,
 * as an agent turns the paths of pasted images into attachments.
 */
function messageText(message: Message): string {
  return normalized(
    (message.parts ?? [])
      .filter((part) => part.kind !== 'image')
      .map((part) => part.text)
      .join(' ')
      .replace(IMAGE_MARK, ' '),
  );
}

/** The words of a sent message, without the paths of its pasted images. */
function sentText(text: string): string {
  return normalized(extractPastedImages(text).text);
}

/**
 * The pending messages the transcript does not hold yet. A message is taken
 * once a message of the user that was not there when it was sent starts like
 * it; a command, once the transcript changed at all, since an agent may keep
 * no trace of it. Each new message of the transcript takes one pending
 * message, so sending the same text twice keeps the second until it shows.
 */
export function remainingPending(
  pending: readonly PendingMessage[],
  messages: readonly Message[],
  knownIds: ReadonlySet<string>,
  revision: string,
): PendingMessage[] {
  const fresh = messages
    .filter((message) => SENT_ROLES.has(message.role) && !knownIds.has(message.id))
    .map(messageText);
  return pending.filter((entry) => {
    if (entry.command) {
      return entry.revision === revision;
    }
    const start = sentText(entry.text).slice(0, IDENTIFYING_LENGTH);
    const index = fresh.findIndex((text) => text.startsWith(start) || start.startsWith(text));
    if (index < 0) {
      return true;
    }
    fresh.splice(index, 1);
    return false;
  });
}

/**
 * What follows the messages of the transcript: those sent that it does not hold
 * yet, then the shell command that runs, which it holds only once it ends. The
 * command shows once when it was sent from the chat.
 */
export function upcomingMessages(
  pending: readonly PendingMessage[],
  runningCommand: string,
): Message[] {
  if (!runningCommand) {
    return pending.map(pendingAsMessage);
  }
  const text = `!${runningCommand}`;
  const sent = pending.findIndex((entry) => normalized(entry.text) === normalized(text));
  return [
    ...pending.filter((_, index) => index !== sent).map(pendingAsMessage),
    { id: 'running-command', role: ROLE_RUNNING, time: '', parts: [{ kind: 'text', text }] },
  ];
}

/** A pending message as the chat draws it. */
export function pendingAsMessage(entry: PendingMessage): Message {
  return {
    id: entry.id,
    role: ROLE_SENDING,
    time: new Date(entry.sentAt).toISOString(),
    parts: [{ kind: 'text', text: entry.text }],
  };
}

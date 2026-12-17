import type { Message } from '@backend/features/conversations';

/** The role the transcript gives the messages that wait in the agent's queue. */
export const ROLE_QUEUED = 'queued';

/** The notice the transcript holds once the agent compacted its conversation. */
const COMPACTED_NOTICE = 'Conversation compacted';

/** The words of a message, without its images and tools. */
export function textOf(message: Message): string {
  return (message.parts ?? [])
    .filter((part) => part.kind === 'text')
    .map((part) => part.text)
    .join('\n');
}

/** The words of a queued message, as typed. */
export function queuedText(message: Message): string {
  return (message.parts ?? [])
    .filter((part) => part.kind !== 'image')
    .map((part) => part.text)
    .join('\n');
}

/** Whether a message shows anything once its tool calls are hidden. */
export function showsWithoutTools(message: Message): boolean {
  return message.role !== 'assistant' || (message.parts ?? []).some((part) => part.kind !== 'tool');
}

/** Tells whether a message holds words, rather than only tools and reasoning. */
export function saysSomething(message: Message): boolean {
  return (
    message.role !== 'assistant' ||
    (message.parts ?? []).some((part) => part.kind === 'text' && part.text.trim() !== '')
  );
}

/** Tells whether the transcript gained the notice of a compaction. */
export function compactionEnded(
  previous: readonly Message[],
  messages: readonly Message[],
): boolean {
  const known = new Set(previous.map((message) => message.id));
  return messages.some(
    (message) =>
      !known.has(message.id) &&
      message.role === 'notice' &&
      message.parts?.[0]?.text === COMPACTED_NOTICE,
  );
}

import type { FactoryTask } from './factory-task';

/** The longest name a mention gets from the title of its task. */
const MENTION_MAXIMUM_LENGTH = 40;
/** How much of its identifier tells a task from another with the same title. */
const IDENTIFIER_LENGTH = 4;
const MENTION = /(^|\s)@([^\s@]+)/gu;
const TRAILING_PUNCTUATION = /[.,;:!?)]+$/;

/** The tasks by the name that mentions them. */
export type Mentions = ReadonlyMap<string, FactoryTask>;

/** Names the tasks from their titles; those with the same title take part of their identifier. */
export function mentionsOf(entries: readonly FactoryTask[]): Mentions {
  const names = entries.map((entry) => nameOf(entry.task.title));
  return new Map(
    entries.map((entry, index) => {
      const name = names[index];
      const shared = !name || names.filter((other) => other === name).length > 1;
      const identifier = entry.task.id.slice(0, IDENTIFIER_LENGTH);
      return [shared ? [name, identifier].filter(Boolean).join('-') : name, entry];
    }),
  );
}

/** The tasks that match a query, those whose name starts with it first. */
export function matchingMentions(
  mentions: Mentions,
  query: string,
  limit: number,
): [string, FactoryTask][] {
  const wanted = nameOf(query);
  const matching = [...mentions].filter(([name]) => name.includes(wanted));
  const starting = matching.filter(([name]) => name.startsWith(wanted));
  return [...starting, ...matching.filter((entry) => !starting.includes(entry))].slice(0, limit);
}

/** The tasks a text mentions, each once. */
export function mentionedTasks(text: string, mentions: Mentions): FactoryTask[] {
  const found = [...text.matchAll(MENTION)].map((match) => mentionedBy(match[2], mentions)?.entry);
  return [...new Set(found.filter((entry) => entry !== undefined))];
}

/**
 * The text as the agents read it: without the mentions it starts with, which
 * only tell who it is for, and with the titles of the tasks for the others.
 */
export function withoutMentions(text: string, mentions: Mentions): string {
  let message = text.trim();
  for (;;) {
    const first = /^@(\S+)\s*/u.exec(message);
    if (!first || !mentionedBy(first[1], mentions)) {
      break;
    }
    message = message.slice(first[0].length);
  }
  return message.replace(MENTION, (whole, before: string, name: string) => {
    const mentioned = mentionedBy(name, mentions);
    return mentioned ? `${before}“${mentioned.entry.task.title}”${mentioned.after}` : whole;
  });
}

function mentionedBy(
  written: string,
  mentions: Mentions,
): { entry: FactoryTask; after: string } | undefined {
  const after = TRAILING_PUNCTUATION.exec(written)?.[0] ?? '';
  const entry = mentions.get(written.slice(0, written.length - after.length).toLowerCase());
  return entry && { entry, after };
}

function nameOf(title: string): string {
  return title
    .normalize('NFD')
    .replace(/\p{M}/gu, '')
    .toLowerCase()
    .replace(/[^\p{L}\p{N}]+/gu, '-')
    .slice(0, MENTION_MAXIMUM_LENGTH)
    .replace(/^-|-$/g, '');
}

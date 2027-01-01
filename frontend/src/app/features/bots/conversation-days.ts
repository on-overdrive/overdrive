import type { Conversation } from '@backend/features/bots';

/** The conversations of a day, or of every day before yesterday. */
export interface ConversationDay {
  label: string;
  conversations: Conversation[];
}

type DayLabel = 'Today' | 'Yesterday' | 'Earlier';

/** The calendar day of a date, as the list names it. */
export function dayLabelOf(date: string | Date, now: Date = new Date()): DayLabel {
  const day = new Date(date);
  if (day >= new Date(now.getFullYear(), now.getMonth(), now.getDate())) {
    return 'Today';
  }
  return day >= new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1)
    ? 'Yesterday'
    : 'Earlier';
}

/** Groups conversations by the day of their date, in the order given. */
export function conversationDays(
  conversations: readonly Conversation[],
  dateOf: (conversation: Conversation) => string,
  now: Date = new Date(),
): ConversationDay[] {
  const days = new Map<string, Conversation[]>();
  for (const conversation of conversations) {
    const label = dayLabelOf(dateOf(conversation), now);
    days.set(label, [...(days.get(label) ?? []), conversation]);
  }
  return [...days].map(([label, ofDay]) => ({ label, conversations: ofDay }));
}

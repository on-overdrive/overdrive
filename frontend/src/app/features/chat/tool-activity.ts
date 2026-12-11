import type { Message, ToolCall } from '@backend/features/conversations';

/** The longest an activity reads, in characters. */
const MAXIMUM_ACTIVITY = 90;

/**
 * What a tool does, in words when the agent gave some, such as the
 * description of a command or the reason of an SSH request; else its name
 * and gist.
 */
export function toolActivity(tool: ToolCall): string {
  let words = '';
  try {
    const input = JSON.parse(tool.input) as Record<string, unknown>;
    const said = input['description'] ?? input['reason'];
    words = typeof said === 'string' ? said.trim() : '';
  } catch {
    // Without readable input, the name and the gist tell it.
  }
  if (!words) {
    const name = tool.name.replace(/^mcp__[^_]+(?:_[^_]+)*__/, '');
    words = tool.summary ? `${name}: ${tool.summary}` : name;
  }
  words = words.replace(/\s+/g, ' ');
  return words.length > MAXIMUM_ACTIVITY ? `${words.slice(0, MAXIMUM_ACTIVITY - 1)}…` : words;
}

/** The tool the agent runs now, from the end of the conversation; none when it writes. */
export function runningTool(messages: Message[]): ToolCall | undefined {
  const last = messages.at(-1);
  if (last?.role !== 'assistant') {
    return undefined;
  }
  return (
    [...(last.parts ?? [])].reverse().find((part) => part.tool && !part.tool.done)?.tool ??
    undefined
  );
}

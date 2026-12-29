import type { Message, SubagentRun, ToolCall } from '@backend/features/conversations';
import { friendlyModelName } from '@shared/model-names';
import { EFFORT_LABELS } from '@shared/effort-labels';

/** A subagent the agent started, with the call that started it. */
export interface SubagentEntry {
  key: string;
  call: ToolCall;
  description: string;
  type: string;
  /** The model it really runs with, or the one asked for until that is known. */
  model: string;
  /** The label of its effort, to translate; empty while unknown. */
  effort: string;
  running: boolean;
  /** What stops it; empty when the agent does not tell. */
  subagentId: string;
}

/**
 * The subagents of a conversation, the latest first. The call of one in the
 * background ends at once: only its run tells whether it works. Any other
 * works until its call ends, unless the agent was cut short.
 */
export function subagentEntries(
  messages: readonly Message[],
  runs: readonly SubagentRun[],
  agentAtWork: boolean,
): SubagentEntry[] {
  const runOfCall = new Map(runs.map((run) => [run.callId, run]));
  const entries: SubagentEntry[] = [];
  messages.forEach((message, messageIndex) =>
    (message.parts ?? []).forEach((part, partIndex) => {
      const call = part.tool;
      if (!call?.subagent) {
        return;
      }
      const run = runOfCall.get(call.id);
      entries.push({
        key: call.id || `${messageIndex}:${partIndex}`,
        call,
        description: call.subagent.description || call.summary || call.name,
        type: call.subagent.type,
        model: friendlyModelName(run?.model || call.subagent.model),
        effort: run?.effort ? (EFFORT_LABELS[run.effort] ?? run.effort) : '',
        running: call.done ? (run?.running ?? false) : agentAtWork,
        subagentId: run?.subagentId ?? '',
      });
    }),
  );
  return entries.reverse();
}

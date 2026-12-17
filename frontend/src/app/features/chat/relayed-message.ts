/**
 * A message Overdrive typed into an agent for someone else than the user:
 * another agent, a bot, the command line, or Overdrive about the team. The
 * backend writes these headers: see cli_agent_adapters.go and teams.
 */
export interface RelayedMessage {
  /** Who sent it, as the header names it. */
  sender: string;
  /** Whether Overdrive itself reports on the team. */
  fromTeam: boolean;
  body: string;
}

const FROM_SOMEONE = /^A message from (.+?), not from the user, sent through Overdrive:\n\n/;
const FROM_TEAM = /^A message from Overdrive about your team, not from the user:\n\n/;

/** The relayed message the text is, or undefined for a message of the user. */
export function relayedMessage(text: string): RelayedMessage | undefined {
  const team = FROM_TEAM.exec(text);
  if (team) {
    return { sender: 'Overdrive', fromTeam: true, body: text.slice(team[0].length) };
  }
  const someone = FROM_SOMEONE.exec(text);
  if (someone) {
    return { sender: someone[1], fromTeam: false, body: text.slice(someone[0].length) };
  }
  return undefined;
}

/** The first line of the message, to show it folded. */
export function relayedSummary(message: RelayedMessage): string {
  return message.body.trim().split('\n', 1)[0] ?? '';
}

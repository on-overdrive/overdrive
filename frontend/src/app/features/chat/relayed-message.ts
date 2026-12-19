/**
 * A message Overdrive typed into an agent for someone else than the user:
 * another agent, a bot, the command line, Overdrive about the team or about
 * the agents sharing a folder, or Overdrive waking a bot on an event or a schedule. The backend writes these
 * headers: see cli_agent_adapters.go, bot_adapters.go, teams and bots.
 */
export interface RelayedMessage {
  /** Who sent it, as the header names it. */
  sender: string;
  /**
   * Another agent or bot; Overdrive reporting on the team; Overdrive telling
   * an agent about others at work in its folder; or Overdrive itself, which wakes a bot on an event or a schedule.
   */
  origin: 'someone' | 'team' | 'neighbour' | 'overdrive';
  body: string;
}

const FROM_SOMEONE = /^A message from (.+?), not from the user, sent through Overdrive:\n\n/;
const FROM_TEAM = /^A message from Overdrive about your team, not from the user:\n\n/;
const FROM_NEIGHBOUR =
  /^A message from Overdrive about the agents sharing your folder, not from the user:\n\n/;
const FROM_OVERDRIVE = /^A message from Overdrive, not from the user:\n\n/;

/** The relayed message the text is, or undefined for a message of the user. */
export function relayedMessage(text: string): RelayedMessage | undefined {
  const team = FROM_TEAM.exec(text);
  if (team) {
    return { sender: 'Overdrive', origin: 'team', body: text.slice(team[0].length) };
  }
  const neighbour = FROM_NEIGHBOUR.exec(text);
  if (neighbour) {
    return { sender: 'Overdrive', origin: 'neighbour', body: text.slice(neighbour[0].length) };
  }
  const overdrive = FROM_OVERDRIVE.exec(text);
  if (overdrive) {
    return { sender: 'Overdrive', origin: 'overdrive', body: text.slice(overdrive[0].length) };
  }
  const someone = FROM_SOMEONE.exec(text);
  if (someone) {
    return { sender: someone[1], origin: 'someone', body: text.slice(someone[0].length) };
  }
  return undefined;
}

/** The first line of the message, to show it folded. */
export function relayedSummary(message: RelayedMessage): string {
  return message.body.trim().split('\n', 1)[0] ?? '';
}

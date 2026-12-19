/** An MCP server a bot gets, with the tools of it the bot leaves out. */
export interface BotServerChoice {
  serverId: string;
  leftOutTools: string[];
}

/** Whether the bot gets the server. */
export function givesServer(choices: BotServerChoice[], serverId: string): boolean {
  return choices.some((choice) => choice.serverId === serverId);
}

/** The choices with the server given to the bot or taken from it; its left out tools are kept. */
export function withServer(
  choices: BotServerChoice[],
  serverId: string,
  given: boolean,
): BotServerChoice[] {
  const others = choices.filter((choice) => choice.serverId !== serverId);
  if (!given) {
    return others;
  }
  const own = choices.find((choice) => choice.serverId === serverId);
  return [...others, own ?? { serverId, leftOutTools: [] }];
}

/** The tools of a server the bot leaves out. */
export function leftOutTools(choices: BotServerChoice[], serverId: string): string[] {
  return choices.find((choice) => choice.serverId === serverId)?.leftOutTools ?? [];
}

/** The choices with one tool of a server offered to the bot or left out; the server is given. */
export function withTool(
  choices: BotServerChoice[],
  serverId: string,
  tool: string,
  offered: boolean,
): BotServerChoice[] {
  const kept = leftOutTools(choices, serverId).filter((name) => name !== tool);
  const leftOut = offered ? kept : [...kept, tool];
  const others = choices.filter((choice) => choice.serverId !== serverId);
  return [...others, { serverId, leftOutTools: leftOut }];
}

/** Adds or removes a name from a list, for the Overdrive tools a bot leaves out. */
export function withName(names: string[], name: string, present: boolean): string[] {
  const others = names.filter((candidate) => candidate !== name);
  return present ? [...others, name] : others;
}

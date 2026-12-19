import type { Bot, Draft } from '@backend/features/bots';
import type { BotServerChoice } from './bot-server-choices';

/** What a bot is given besides its name, agent and face. */
export interface BotCapabilities {
  model: string;
  effort: string;
  /** The context profile; empty for none. */
  profileIdentifier: string;
  servers: BotServerChoice[];
  /** The tools of Overdrive the bot leaves out. */
  leftOutOverdriveTools: string[];
}

/** The capabilities of a bot; none for a bot not created yet. */
export function capabilitiesOf(bot: Bot | undefined): BotCapabilities {
  return {
    model: bot?.choice?.model ?? '',
    effort: bot?.choice?.effort ?? '',
    profileIdentifier: bot?.profileIdentifier ?? '',
    servers: (bot?.servers ?? []).map((server) => ({
      serverId: server.serverId,
      leftOutTools: server.leftOutTools ?? [],
    })),
    leftOutOverdriveTools: bot?.leftOutOverdriveTools ?? [],
  };
}

/** The draft that saves a bot with other capabilities, the rest unchanged. */
export function draftWith(
  bot: Pick<Bot, 'name' | 'providerIdentifier' | 'avatar'>,
  capabilities: BotCapabilities,
): Draft {
  return {
    name: bot.name,
    providerIdentifier: bot.providerIdentifier,
    avatar: bot.avatar,
    choice: { model: capabilities.model, effort: capabilities.effort },
    profileIdentifier: capabilities.profileIdentifier,
    servers: capabilities.servers,
    leftOutOverdriveTools: capabilities.leftOutOverdriveTools,
  };
}

import type { ConnectionDraft } from '@core/integrations/ssh-connections-store';
import { parseSSHCommand, type ParsedSSHCommand } from './ssh-command';

/** Beyond these, the hosts are rarely used. */
const MAXIMUM_SUGGESTIONS = 8;
/** What a host and a user are made of, which leaves out variables and the rest of a shell line. */
const HOST = /^[A-Za-z0-9][\w.:%-]*$/;
const USER = /^[\w.-]*$/;
/** The user of the git hosts, which open no session. */
const GIT_USER = 'git';

/**
 * The connections to suggest from the ssh commands of the shell history: the
 * most used first, then the latest, without those already saved.
 */
export function suggestConnections(
  commands: string[],
  saved: Pick<ConnectionDraft, 'host' | 'user' | 'port'>[],
): ParsedSSHCommand[] {
  const known = new Set(saved.map(destinationOf));
  const suggestions = new Map<string, { connection: ParsedSSHCommand; uses: number }>();
  for (const command of commands) {
    const connection = parseSSHCommand(command);
    if (
      !connection ||
      !HOST.test(connection.host) ||
      !USER.test(connection.user) ||
      connection.user === GIT_USER
    ) {
      continue;
    }
    const destination = destinationOf(connection);
    const suggestion = suggestions.get(destination);
    if (suggestion) {
      suggestion.uses++;
      suggestion.connection.identityFile ||= connection.identityFile;
    } else if (!known.has(destination)) {
      suggestions.set(destination, { connection, uses: 1 });
    }
  }
  return [...suggestions.values()]
    .sort((first, second) => second.uses - first.uses)
    .slice(0, MAXIMUM_SUGGESTIONS)
    .map((suggestion) => suggestion.connection);
}

/** Where a connection goes, such as deploy@api.example.com:2222. */
export function destinationOf({
  host,
  user,
  port,
}: Pick<ConnectionDraft, 'host' | 'user' | 'port'>): string {
  return `${user ? `${user}@` : ''}${host}${port ? `:${port}` : ''}`;
}

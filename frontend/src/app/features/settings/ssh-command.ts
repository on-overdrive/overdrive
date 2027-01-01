import type { ConnectionDraft } from '@core/integrations/ssh-connections-store';

/** The options of ssh followed by a value, such as -p 22. */
const OPTIONS_WITH_VALUE = new Set('BbcDEeFIiJLlmOoPpQRSWw'.split(''));

/** What an ssh command line says about a connection. */
export type ParsedSSHCommand = Pick<ConnectionDraft, 'host' | 'user' | 'port' | 'identityFile'>;

/**
 * Reads the host, user, port and key of a command such as
 * `ssh -p 2222 -i ~/.ssh/key deploy@api.example.com`, or undefined when the
 * text is not an ssh command. Options may follow the host, as ssh reads them;
 * the remote command after them is ignored.
 */
export function parseSSHCommand(text: string): ParsedSSHCommand | undefined {
  const words = splitWords(text.trim());
  if (words[0] !== 'ssh' && !words[0]?.endsWith('/ssh')) {
    return undefined;
  }
  const parsed: ParsedSSHCommand = { host: '', user: '', port: 0, identityFile: '' };
  for (let position = 1; position < words.length; position++) {
    const word = words[position];
    if (word === '--') {
      position++;
      if (!parsed.host && position < words.length) {
        applyDestination(parsed, words[position]);
      }
      break;
    }
    if (!word.startsWith('-') || word.length < 2) {
      if (parsed.host) {
        break;
      }
      applyDestination(parsed, word);
      continue;
    }
    // Flags may be grouped, as in -vp 22; the first one taking a value ends the group.
    for (let index = 1; index < word.length; index++) {
      const flag = word[index];
      if (!OPTIONS_WITH_VALUE.has(flag)) {
        continue;
      }
      let value = word.slice(index + 1);
      if (value === '') {
        position++;
        value = words[position] ?? '';
      }
      applyOption(parsed, flag, value);
      break;
    }
  }
  return parsed.host ? parsed : undefined;
}

function applyOption(parsed: ParsedSSHCommand, flag: string, value: string): void {
  if (flag === 'p') {
    parsed.port = portOf(value);
  } else if (flag === 'l') {
    parsed.user = value;
  } else if (flag === 'i') {
    parsed.identityFile = value;
  } else if (flag === 'o') {
    const separator = value.search(/[=\s]/);
    if (separator < 0) {
      return;
    }
    const key = value.slice(0, separator).toLowerCase();
    const setting = value.slice(separator + 1).trim();
    if (key === 'port') {
      parsed.port = portOf(setting);
    } else if (key === 'user') {
      parsed.user = setting;
    } else if (key === 'identityfile') {
      parsed.identityFile = setting;
    }
  }
}

/** Reads [user@]host, or ssh://[user@]host[:port]. */
function applyDestination(parsed: ParsedSSHCommand, destination: string): void {
  let rest = destination;
  const isURI = rest.startsWith('ssh://');
  if (isURI) {
    rest = rest.slice('ssh://'.length).replace(/\/.*$/, '');
  }
  const at = rest.lastIndexOf('@');
  if (at >= 0) {
    parsed.user = rest.slice(0, at);
    rest = rest.slice(at + 1);
  }
  if (isURI) {
    const port = /^(\[[^\]]+\]|[^:]+):(\d+)$/.exec(rest);
    if (port) {
      rest = port[1];
      parsed.port = portOf(port[2]);
    }
    rest = rest.replace(/^\[(.*)\]$/, '$1');
  }
  parsed.host = rest;
}

function portOf(value: string): number {
  const port = Number.parseInt(value, 10);
  return Number.isInteger(port) && port > 0 && port <= 65535 ? port : 0;
}

/** Splits a command line into words, as a shell would with quotes and backslashes. */
function splitWords(text: string): string[] {
  const words: string[] = [];
  let current = '';
  let started = false;
  let quote: '"' | "'" | undefined;
  for (let index = 0; index < text.length; index++) {
    const character = text[index];
    if (quote) {
      if (character === quote) {
        quote = undefined;
      } else if (character === '\\' && quote === '"' && index + 1 < text.length) {
        current += text[++index];
      } else {
        current += character;
      }
    } else if (character === '"' || character === "'") {
      quote = character;
      started = true;
    } else if (character === '\\' && index + 1 < text.length) {
      current += text[++index];
      started = true;
    } else if (/\s/.test(character)) {
      if (started) {
        words.push(current);
        current = '';
        started = false;
      }
    } else {
      current += character;
      started = true;
    }
  }
  if (started) {
    words.push(current);
  }
  return words;
}

/** A connection name made of the host, such as api for api.example.com. */
export function nameOfHost(host: string): string {
  const label = /^[\d.:[\]]+$/.test(host) ? host : host.split('.')[0];
  return label
    .replace(/[^A-Za-z0-9._-]+/g, '-')
    .replace(/^[^A-Za-z0-9]+/, '')
    .slice(0, 40);
}

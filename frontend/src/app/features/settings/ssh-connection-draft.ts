import { Authentication } from '@backend/features/sshconnections';
import type { ConnectionDraft } from '@core/integrations/ssh-connections-store';

/** The fields of a connection the editor changes. */
const DRAFT_FIELDS: (keyof ConnectionDraft)[] = [
  'id',
  'name',
  'host',
  'user',
  'port',
  'identityFile',
  'authentication',
  'description',
];

/** A new connection, with every field empty. */
export const EMPTY_DRAFT: ConnectionDraft = {
  id: '',
  name: '',
  host: '',
  user: '',
  port: 0,
  identityFile: '',
  authentication: Authentication.AuthenticationKey,
  description: '',
};

/** The editable fields of a saved connection, or an empty draft. */
export function draftOf(connection: ConnectionDraft | undefined): ConnectionDraft {
  const draft = { ...EMPTY_DRAFT };
  if (connection) {
    for (const field of DRAFT_FIELDS) {
      Object.assign(draft, { [field]: connection[field] });
    }
  }
  return draft;
}

/** Whether the draft differs from what was saved. */
export function draftChanged(saved: ConnectionDraft | undefined, draft: ConnectionDraft): boolean {
  const original = draftOf(saved);
  return DRAFT_FIELDS.some((field) => draft[field] !== original[field]);
}

/** Whether a connection signs in with a key, whatever opens it. */
export function signsInWithKey(authentication: Authentication): boolean {
  return (
    authentication === Authentication.AuthenticationKey ||
    authentication === Authentication.AuthenticationKeyAsk ||
    authentication === Authentication.AuthenticationKeySaved
  );
}

/** Whether the password or the passphrase is saved. */
export function savesSecret(authentication: Authentication): boolean {
  return (
    authentication === Authentication.AuthenticationSaved ||
    authentication === Authentication.AuthenticationKeySaved
  );
}

/**
 * Whether the secret saved before still serves the draft: a password goes only
 * to its host, a passphrase opens only its key.
 */
export function secretStored(saved: ConnectionDraft | undefined, draft: ConnectionDraft): boolean {
  if (
    !saved ||
    !savesSecret(draft.authentication) ||
    saved.authentication !== draft.authentication
  ) {
    return false;
  }
  return signsInWithKey(draft.authentication)
    ? saved.identityFile === draft.identityFile.trim()
    : saved.host === draft.host.trim();
}

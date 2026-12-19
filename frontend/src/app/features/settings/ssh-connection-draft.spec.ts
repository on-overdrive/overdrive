import { Authentication } from '@backend/features/sshconnections';
import { EMPTY_DRAFT, draftChanged, draftOf } from './ssh-connection-draft';

const SAVED = {
  id: 'connection',
  name: 'prod',
  host: 'prod.example.com',
  user: 'deploy',
  port: 2222,
  identityFile: '~/.ssh/deploy',
  authentication: Authentication.AuthenticationKey,
  description: 'The API servers',
};

describe('draftOf', () => {
  it('keeps only the fields the editor changes', () => {
    expect(draftOf({ ...SAVED, createdAt: '2026-12-04' } as typeof SAVED)).toEqual(SAVED);
  });

  it('starts a new connection empty', () => {
    expect(draftOf(undefined)).toEqual(EMPTY_DRAFT);
  });
});

describe('draftChanged', () => {
  it('sees no change in the saved values', () => {
    expect(draftChanged(SAVED, { ...SAVED })).toBe(false);
  });

  it('sees a changed field', () => {
    expect(draftChanged(SAVED, { ...SAVED, port: 22 })).toBe(true);
  });

  it('sees a new connection as changed once a field is filled', () => {
    expect(draftChanged(undefined, EMPTY_DRAFT)).toBe(false);
    expect(draftChanged(undefined, { ...EMPTY_DRAFT, name: 'prod' })).toBe(true);
  });
});

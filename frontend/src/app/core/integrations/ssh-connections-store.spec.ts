import { describe, expect, it } from 'vitest';
import { Authentication } from '@backend/features/sshconnections';
import { connectionToSave } from './ssh-connections-store';

describe('connectionToSave', () => {
  it('sends a creation date the backend can decode as a time', () => {
    const connection = connectionToSave({
      id: '',
      name: 'raspberry',
      host: '192.168.1.20',
      user: 'pi',
      port: 22,
      identityFile: '',
      authentication: Authentication.AuthenticationKey,
      description: 'Raspberry',
    });
    // Go decodes RFC 3339 times only: an empty text failed every save.
    expect(connection.createdAt).toMatch(/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z$/);
    expect(connection.name).toBe('raspberry');
  });
});

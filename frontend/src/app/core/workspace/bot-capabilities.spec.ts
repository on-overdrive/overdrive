import { describe, expect, it } from 'vitest';
import type { Bot } from '@backend/features/bots';
import { capabilitiesOf, draftWith } from './bot-capabilities';

describe('the capabilities of a bot', () => {
  it('start empty for a bot not created yet', () => {
    expect(capabilitiesOf(undefined)).toEqual({
      model: '',
      effort: '',
      profileIdentifier: '',
      servers: [],
      leftOutOverdriveTools: [],
    });
  });

  it('go back to the backend in a draft', () => {
    const bot = {
      name: 'Atlas',
      providerIdentifier: 'claude-code',
      avatar: {},
      choice: { model: 'haiku', effort: 'low' },
      profileIdentifier: 'review',
      servers: [{ serverId: 'github', leftOutTools: null }],
      leftOutOverdriveTools: ['ssh_run'],
    } as unknown as Bot;
    const capabilities = capabilitiesOf(bot);
    expect(capabilities.servers).toEqual([{ serverId: 'github', leftOutTools: [] }]);
    expect(draftWith(bot, capabilities)).toMatchObject({
      name: 'Atlas',
      choice: { model: 'haiku', effort: 'low' },
      leftOutOverdriveTools: ['ssh_run'],
    });
  });
});

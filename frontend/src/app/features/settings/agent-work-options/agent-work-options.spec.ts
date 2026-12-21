import { describe, expect, it } from 'vitest';
import { AgentWork } from '@backend/domain';
import { withChoice } from './agent-work-options';

const { AgentWorkSchedule: SCHEDULE, AgentWorkBot: BOT } = AgentWork;

describe('withChoice', () => {
  it('changes one part of a kind of work and keeps the rest', () => {
    const choices = {
      [SCHEDULE]: { model: 'haiku', effort: '' },
      [BOT]: { model: '', effort: 'low' },
    };
    expect(withChoice(choices, SCHEDULE, { effort: 'low' })).toEqual({
      [SCHEDULE]: { model: 'haiku', effort: 'low' },
      [BOT]: { model: '', effort: 'low' },
    });
  });

  it('leaves out a kind of work back to the defaults', () => {
    const choices = { [SCHEDULE]: { model: 'haiku', effort: '' } };
    expect(withChoice(choices, SCHEDULE, { model: ' ' })).toEqual({});
  });
});

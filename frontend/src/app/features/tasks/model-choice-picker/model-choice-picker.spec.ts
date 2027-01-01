import { describe, expect, it } from 'vitest';
import { AgentWork } from '@backend/domain';
import { defaultChoice } from './model-choice-picker';

const REVIEW = AgentWork.AgentWorkReview;

describe('defaultChoice', () => {
  it('takes the model of the kind of work, or else the one of the agent', () => {
    const options = { mode: '', model: 'opus', extraArguments: '', sandboxed: false };

    expect(defaultChoice(undefined, REVIEW)).toEqual({ model: '', effort: '' });
    expect(defaultChoice(options, REVIEW)).toEqual({ model: 'opus', effort: '' });
    expect(
      defaultChoice({ ...options, work: { [REVIEW]: { model: '', effort: 'low' } } }, REVIEW),
    ).toEqual({ model: 'opus', effort: 'low' });
    expect(
      defaultChoice({ ...options, work: { [REVIEW]: { model: 'haiku', effort: '' } } }, REVIEW),
    ).toEqual({ model: 'haiku', effort: '' });
  });
});

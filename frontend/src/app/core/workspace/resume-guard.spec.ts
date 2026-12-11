import { describe, expect, it } from 'vitest';
import { planShareSentences } from './resume-guard';

/** Fills the placeholders, as the translation of English does. */
function fill(key: string, parameters: Record<string, string>): string {
  return key.replace(/\{(\w+)\}/g, (_, name: string) => parameters[name] ?? '');
}

describe('planShareSentences', () => {
  it('tells how much of each limit resuming would use', () => {
    expect(
      planShareSentences(
        {
          fiveHour: { percentage: 6.4, usedPercentage: 42 },
          sevenDay: { percentage: 0.3, usedPercentage: 18.6 },
        },
        fill,
      ),
    ).toEqual([
      'It would use about 6% of the 5-hour limit of Claude, now at 42%.',
      'It would use about <1% of the weekly limit of Claude, now at 19%.',
    ]);
  });

  it('leaves out a limit whose pace is unknown', () => {
    expect(
      planShareSentences({ fiveHour: null, sevenDay: { percentage: 2, usedPercentage: 0 } }, fill),
    ).toEqual(['It would use about 2% of the weekly limit of Claude, now at 0%.']);
    expect(planShareSentences(null, fill)).toEqual([]);
  });
});

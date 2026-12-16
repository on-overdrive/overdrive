import type { UsageAlertEvent } from '@backend/domain';
import { describe, expect, it } from 'vitest';
import { alertDetails, alertTaskId, alertTitle } from './usage-alerts';

function alertOf(change: Partial<UsageAlertEvent>): UsageAlertEvent {
  return {
    window: 'fiveHour',
    level: 'limit',
    usedPercentage: 60,
    projectedPercentage: 100,
    limitAt: null,
    resetsAt: '2026-12-16T18:00:00Z',
    consumers: [],
    ...change,
  } as UsageAlertEvent;
}

describe('usage alerts', () => {
  it('names the window and the level', () => {
    expect(alertTitle(alertOf({}))).toBe('The 5-hour limit will be reached');
    expect(alertTitle(alertOf({ window: 'sevenDay', level: 'threshold' }))).toBe(
      'The weekly limit fills up fast',
    );
    expect(alertTitle(alertOf({ window: 'other' }))).toBe('');
  });

  it('names the conversations responsible with their part', () => {
    const alert = alertOf({
      level: 'threshold',
      projectedPercentage: 86.4,
      consumers: [
        { taskId: '', terminalId: '', title: 'Refactor the login', share: 0.62 },
        { taskId: 'task', terminalId: '', title: 'Fix the tests', share: 0.251 },
      ],
    });
    expect(alertDetails(alert, 'en')).toBe('→ 86% · Refactor the login 62% · Fix the tests 25%');
    expect(alertTaskId(alert)).toBe('task');
  });

  it('tells when the limit is reached', () => {
    const details = alertDetails(alertOf({ limitAt: '2026-12-16T15:40:00Z' }), 'en');
    expect(details.startsWith('≈ ')).toBe(true);
    expect(alertTaskId(alertOf({}))).toBeUndefined();
  });
});

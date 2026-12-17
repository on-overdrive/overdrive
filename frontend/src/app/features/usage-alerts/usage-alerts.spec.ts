import type { UsageAlertEvent } from '@backend/domain';
import { describe, expect, it } from 'vitest';
import { alertRows, alertSummary, alertTaskId, alertTitle } from './usage-alerts';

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

  it('names the project of the conversations responsible, with their part', () => {
    const alert = alertOf({
      level: 'threshold',
      projectedPercentage: 86.4,
      consumers: [
        { taskId: '', terminalId: '', title: 'folder', project: 'folder', share: 0.62 },
        { taskId: 'task', terminalId: '', title: 'main', project: 'shop', share: 0.251 },
      ],
    });
    expect(alertSummary(alert, 'en').values).toEqual({ share: '86%' });
    expect(alertRows(alert)).toEqual([
      { label: 'folder', value: '62%' },
      { label: 'shop / main', value: '25%' },
    ]);
    expect(alertTaskId(alert)).toBe('task');
  });

  it('tells when the limit is reached', () => {
    const summary = alertSummary(alertOf({ limitAt: '2026-12-16T15:40:00Z' }), 'en');
    expect(summary.text).toContain('{time}');
    expect(summary.values['time']).toMatch(/:40/);
    expect(alertTaskId(alertOf({}))).toBeUndefined();
  });
});

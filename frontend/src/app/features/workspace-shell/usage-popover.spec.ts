import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import type { WindowReport } from '@backend/features/usage';
import { UsagePopover } from './usage-popover';

const report = (window: string): WindowReport =>
  ({
    window,
    usedPercentage: 96,
    startsAt: '2026-12-16T18:00:00Z',
    resetsAt: '2026-12-16T23:00:00Z',
    points: [],
    projection: null,
    tokens: { total: 0, apiCost: 0 },
    consumers: [],
  }) as unknown as WindowReport;

describe('UsagePopover', () => {
  it('hides the figures of a window until those of the other one arrive', async () => {
    const fixture = TestBed.createComponent(UsagePopover);
    const popover = fixture.componentInstance as unknown as {
      report: { set(value: WindowReport): void };
    };
    const loading = () =>
      (fixture.nativeElement as HTMLElement)
        .querySelector('.report')!
        .classList.contains('loading');

    popover.report.set(report('fiveHour'));
    await fixture.whenStable();
    expect(loading()).toBe(false);

    fixture.componentRef.setInput('window', 'sevenDay');
    await fixture.whenStable();
    expect(loading()).toBe(true);

    popover.report.set(report('sevenDay'));
    await fixture.whenStable();
    expect(loading()).toBe(false);
  });
});

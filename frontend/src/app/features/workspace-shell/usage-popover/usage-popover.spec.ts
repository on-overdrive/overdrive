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
  it('shows blocks in place of the figures until the first report, then the failure if any', async () => {
    const fixture = TestBed.createComponent(UsagePopover);
    const element = fixture.nativeElement as HTMLElement;
    await fixture.whenStable();
    expect(element.querySelectorAll('.loading .placeholder').length).toBe(6);
    expect(element.querySelector('.empty')).toBeNull();

    const popover = fixture.componentInstance as unknown as {
      failure: { set(value: string): void };
    };
    popover.failure.set('Claude Code has not reported this limit yet');
    await fixture.whenStable();
    expect(element.querySelector('.loading')).toBeNull();
    expect(element.querySelector('.empty')?.textContent).toContain('not reported');
  });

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

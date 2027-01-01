import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { StaleBranchesStore } from '@features/stale-branches/stale-branches-store';
import { StaleBranchesSettingsCard } from './stale-branches-settings-card';

describe('StaleBranchesSettingsCard', () => {
  it('stacks the kept branches under their label, without the height a label of a row takes', async () => {
    const store = {
      enabled: signal(true),
      days: signal(14),
      kept: signal(['release/*']),
      count: signal(0),
      deleted: signal([]),
    };
    TestBed.configureTestingModule({
      providers: [{ provide: StaleBranchesStore, useValue: store }],
    });
    const fixture = TestBed.createComponent(StaleBranchesSettingsCard);
    await fixture.whenStable();
    const row = (fixture.nativeElement as HTMLElement).querySelector('.patterns')?.parentElement;
    // Only this class resets the width of the label, which a column reads as a height.
    expect(row?.classList).toContain('stacked');
  });
});

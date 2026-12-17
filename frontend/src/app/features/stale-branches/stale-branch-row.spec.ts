import { Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import type { StaleBranch } from '@backend/features/sourcecontrol';
import { StaleBranchRow } from './stale-branch-row';

@Component({
  imports: [StaleBranchRow],
  template: `<ul>
    <li
      appStaleBranchRow
      [branch]="branch()"
      [selected]="selected()"
      (toggled)="toggles.push($event)"
      (kept)="kept = kept + 1"
    ></li>
  </ul>`,
})
class Host {
  readonly branch = signal<StaleBranch>({
    name: 'feature/login',
    remote: '',
    lastCommitAt: '2026-09-01T10:00:00Z',
    commit: 'abc1234',
    author: 'Ada',
    subject: 'Fix the build',
    merged: false,
    onlyHere: true,
  });
  readonly selected = signal(true);
  readonly toggles: boolean[] = [];
  kept = 0;
}

describe('StaleBranchRow', () => {
  async function render() {
    const fixture = TestBed.createComponent(Host);
    await fixture.whenStable();
    const row = (fixture.nativeElement as HTMLElement).querySelector('li')!;
    return { fixture, row };
  }

  it('warns of a branch that holds the only copy of its commits', async () => {
    const { row } = await render();

    expect(row.classList).toContain('selected');
    expect(row.querySelector('.badge.risky')).not.toBeNull();
    expect(row.querySelector('.details')?.textContent).toContain('Fix the build');
  });

  it('tells when its box changes and when it is kept', async () => {
    const { fixture, row } = await render();
    const box = row.querySelector<HTMLInputElement>('input[type="checkbox"]')!;

    box.checked = false;
    box.dispatchEvent(new Event('change'));
    row.querySelector<HTMLButtonElement>('.keep')!.click();

    expect(fixture.componentInstance.toggles).toEqual([false]);
    expect(fixture.componentInstance.kept).toBe(1);
  });
});

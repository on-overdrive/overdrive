import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { StaleBranch } from '@backend/features/sourcecontrol';
import { StaleBranchesSelection } from '../stale-branches-selection';
import { StaleBranchesStore } from '../stale-branches-store';
import { StaleBranchRow } from './stale-branch-row';

function branch(remote: string): StaleBranch {
  return {
    name: 'feature/login',
    remote,
    lastCommitAt: '2026-09-01T10:00:00Z',
    commit: 'abc1234',
    author: 'Ada',
    subject: 'Fix the build',
    merged: false,
    onlyHere: false,
  };
}

describe('StaleBranchRow', () => {
  let fixture: ComponentFixture<StaleBranchRow>;
  let selection: StaleBranchesSelection;
  const local = branch('');
  const remote = branch('origin');
  const row = () => fixture.nativeElement as HTMLElement;

  beforeEach(async () => {
    TestBed.configureTestingModule({ providers: [StaleBranchesSelection] });
    selection = TestBed.inject(StaleBranchesSelection);
    fixture = TestBed.createComponent(StaleBranchRow);
    fixture.componentRef.setInput('projectId', 'project');
    fixture.componentRef.setInput('group', { name: local.name, copies: [local, remote] });
    await fixture.whenStable();
  });

  afterEach(() => fixture.destroy());

  it('shows a branch once, warning that deleting both copies loses its commits', () => {
    expect(row().querySelector('.badge.risky')).not.toBeNull();
    expect(row().querySelector('.details')?.textContent).toContain('Fix the build');
    expect(row().querySelectorAll('button.copy')).toHaveLength(2);
  });

  it('ticks every copy with its box, and one copy with its chip', async () => {
    const box = row().querySelector<HTMLInputElement>('input[type="checkbox"]')!;
    box.checked = true;
    box.dispatchEvent(new Event('change'));
    await fixture.whenStable();
    expect(selection.isSelected('project', local)).toBe(true);
    expect(selection.isSelected('project', remote)).toBe(true);

    row().querySelectorAll<HTMLButtonElement>('button.copy')[1]!.click();
    await fixture.whenStable();
    expect(selection.isSelected('project', remote)).toBe(false);
    expect(box.indeterminate).toBe(true);
  });

  it('keeps every copy', () => {
    const keep = vi.spyOn(TestBed.inject(StaleBranchesStore), 'keep').mockImplementation(() => {});
    row().querySelector<HTMLButtonElement>('.keep')!.click();
    expect(keep.mock.calls).toEqual([
      ['project', local],
      ['project', remote],
    ]);
  });
});

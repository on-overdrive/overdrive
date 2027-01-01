import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { BaseResult, CheckResult, Mover, Owner, type TaskMove } from '@backend/features/workflows';
import type { FactoryTask } from '../factory-task';
import { TaskHistory } from './task-history';

describe('TaskHistory', () => {
  let moves: Partial<TaskMove>[];

  beforeEach(() => {
    moves = [];
    vi.stubGlobal('_wails', undefined);
    vi.spyOn(globalThis, 'fetch').mockImplementation(async () => Response.json(moves));
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  const move = (id: number, from: string, to: string, fields: Partial<TaskMove> = {}) => ({
    id,
    fromStageId: from,
    fromStage: from,
    toStageId: to,
    toStage: to,
    movedAt: new Date().toISOString(),
    movedBy: Mover.MoverAgent,
    report: '',
    checks: CheckResult.$zero,
    output: '',
    base: null,
    stopped: false,
    unconfined: false,
    ...fields,
  });

  async function show(stageId: string, owner: Owner) {
    const fixture = TestBed.createComponent(TaskHistory);
    const entry = { task: { id: 'task' }, stage: { id: stageId }, owner } as FactoryTask;
    fixture.componentRef.setInput('entry', entry);
    fixture.detectChanges();
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect((fixture.nativeElement as HTMLElement).querySelector('li')).not.toBeNull();
    });
    return { fixture, host: fixture.nativeElement as HTMLElement };
  }

  it('shows the report to the user who takes over, and what the checks gave', async () => {
    moves = [
      move(1, '', 'build', { movedBy: Mover.MoverUser }),
      move(2, 'build', 'build', { checks: CheckResult.CheckFailed, output: '2 tests failed' }),
      move(3, 'build', 'review', { checks: CheckResult.CheckPassed, report: 'Added a cart' }),
    ];
    const { host } = await show('review', Owner.OwnerHuman);
    expect(host.querySelector('.report')!.textContent).toContain('Added a cart');
    const lines = [...host.querySelectorAll('li')].map((line) =>
      line.textContent.replace(/\s+/g, ' '),
    );
    expect(lines[0]).toContain('build → review');
    expect(lines[0]).toContain('Checks passed');
    expect(lines[1]).toContain('2 tests failed');
    expect(host.querySelector('.stopped')).toBeNull();
  });

  it('tells what bringing in the base gave', async () => {
    const base = { branch: 'origin/main', files: [], unpushed: false, unconfirmed: false };
    moves = [
      move(1, 'build', 'build', {
        base: { ...base, result: BaseResult.BaseConflicts, stale: false },
      }),
      move(2, 'build', 'check', { base: { ...base, result: BaseResult.BaseMerged, stale: true } }),
      move(3, 'check', 'build', {
        base: { ...base, result: BaseResult.BaseUpToDate, stale: false },
      }),
    ];
    moves.unshift(
      move(0, 'build', 'build', {
        base: { ...base, branch: '', result: BaseResult.BaseUnknown, stale: false },
      }),
    );
    const { host } = await show('build', Owner.OwnerAgent);
    const lines = [...host.querySelectorAll('li')].map((line) => line.textContent);
    expect(lines[3]).toContain('The target of the pull request could not be read');
    expect(lines[0]).not.toContain('origin/main');
    expect(lines[1]).toContain('Merged the latest origin/main');
    expect(lines[1]).toContain('could not be reached');
    expect(lines[2]).toContain('Conflicts with origin/main');
  });

  it('tells which checks ran outside the sandbox', async () => {
    moves = [
      move(1, 'build', 'build', { checks: CheckResult.CheckFailed }),
      move(2, 'build', 'check', { checks: CheckResult.CheckPassed, unconfined: true }),
    ];
    const { host } = await show('check', Owner.OwnerAgent);
    const lines = [...host.querySelectorAll('li')].map((line) => line.textContent);
    expect(lines[0]).toContain('Outside the sandbox, as you allowed');
    expect(lines[1]).not.toContain('Outside the sandbox');
  });

  it('keeps the report in the history while an agent works', async () => {
    moves = [move(1, 'build', 'check', { report: 'Added a cart' })];
    const { host } = await show('check', Owner.OwnerAgent);
    expect(host.querySelector('.report')).toBeNull();
    expect(host.querySelector('details')!.textContent).toContain('Added a cart');
  });

  it('tells why a task that came back too often waits for the user', async () => {
    moves = [move(1, 'check', 'build', { stopped: true })];
    expect((await show('build', Owner.OwnerHuman)).host.querySelector('.stopped')).not.toBeNull();
    expect((await show('build', Owner.OwnerAgent)).host.querySelector('.stopped')).toBeNull();
  });

  it('tells the user to merge the work an agent is done with, and shows its report', async () => {
    moves = [
      move(1, 'build', 'check', { report: 'Added a cart' }),
      move(2, 'check', 'check', { report: 'No bug found' }),
    ];
    const { host } = await show('check', Owner.OwnerHuman);
    expect(host.querySelector('.waits')!.textContent).toContain('merge its pull request');
    expect(host.querySelector('.report')!.textContent).toContain('No bug found');
    expect(host.querySelector('.report')!.textContent).toContain('check');
    expect((await show('check', Owner.OwnerAgent)).host.querySelector('.waits')).toBeNull();
  });

  it('does not ask for a merge when the user took the task, or the checks kept it', async () => {
    moves = [move(1, 'build', 'build', { movedBy: Mover.MoverUser })];
    expect((await show('build', Owner.OwnerHuman)).host.querySelector('.waits')).toBeNull();
    moves = [move(1, 'build', 'build', { movedBy: Mover.MoverChecks, stopped: true })];
    expect((await show('build', Owner.OwnerHuman)).host.querySelector('.waits')).toBeNull();
  });

  it('shows the last moves first, and the others on demand', async () => {
    moves = Array.from({ length: 7 }, (_, index) => move(index + 1, 'build', `stage ${index}`));
    const { fixture, host } = await show('build', Owner.OwnerAgent);
    expect(host.querySelectorAll('li')).toHaveLength(5);
    expect(host.querySelector('li')!.textContent).toContain('stage 6');
    host.querySelector<HTMLButtonElement>('.button')!.click();
    fixture.detectChanges();
    expect(host.querySelectorAll('li')).toHaveLength(7);
  });
});

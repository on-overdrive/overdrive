import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { CheckResult, Mover, type TaskMove } from '@backend/features/workflows';
import { TaskHistory } from './task-history';

describe('TaskHistory', () => {
  const move = (id: number, from: string, to: string, fields: Partial<TaskMove>) =>
    ({
      id,
      fromStageId: from,
      fromStage: from,
      toStageId: to,
      toStage: to,
      movedAt: new Date().toISOString(),
      movedBy: Mover.MoverChecks,
      checks: CheckResult.$zero,
      act: '',
      ...fields,
    }) as TaskMove;
  const failed = { checks: CheckResult.CheckFailed };
  const moves = [
    move(1, 'build', 'build', { ...failed, output: '2 tests failed' }),
    move(2, 'build', 'build', { ...failed, output: '1 test failed' }),
    move(3, 'build', 'review', { movedBy: Mover.MoverAgent, report: 'Added a cart' }),
  ];

  function show(shown: TaskMove[], reported?: TaskMove): HTMLElement {
    const fixture = TestBed.createComponent(TaskHistory);
    fixture.componentRef.setInput('moves', shown);
    fixture.componentRef.setInput('reported', reported);
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }
  const words = (element: Element) => element.textContent.replace(/\s+/g, ' ');

  it('is folded, and tells the last thing that happened', () => {
    const host = show(moves);
    expect(host.querySelector('details')!.open).toBe(false);
    expect(words(host.querySelector('summary')!)).toContain('History Moved to review · now');
  });

  it('keeps the reports and every output of the checks', () => {
    const [last, checks] = show(moves).querySelectorAll('li');
    expect(words(last)).toContain('Added a cart');
    expect(words(checks)).toContain('Checks · 2 times · now');
    expect([...checks.querySelectorAll('pre')].map(words)).toEqual([
      '1 test failed',
      '2 tests failed',
    ]);
  });

  it('leaves out the report that shows above, and itself without a history', () => {
    expect(show(moves, moves[2]).textContent).not.toContain('Added a cart');
    expect(show([]).textContent).toBe('');
  });
});

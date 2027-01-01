import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Stage } from '@backend/features/workflows';
import { StageGuards } from './stage-guards';

describe('StageGuards', () => {
  const changed = vi.fn();
  beforeEach(() => changed.mockReset());

  function show(stage: Partial<Stage>): HTMLElement {
    const fixture = TestBed.createComponent(StageGuards);
    fixture.componentRef.setInput('stage', stage);
    fixture.componentInstance.changed.subscribe(changed);
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  it('asks nothing of a stage that says nothing', () => {
    const host = show({});
    const boxes = [...host.querySelectorAll<HTMLInputElement>('input')];
    expect(boxes.map((box) => box.checked)).toEqual([false, false, false]);
    expect(host.textContent).toContain('No limit');
  });

  it('turns the checks and the new conversation on and off', () => {
    const host = show({ freshSession: true });
    host.querySelector<HTMLInputElement>('.checks')!.click();
    expect(changed).toHaveBeenLastCalledWith({ checks: true });
    host.querySelector<HTMLInputElement>('.base')!.click();
    expect(changed).toHaveBeenLastCalledWith({ latestBase: true });
    host.querySelector<HTMLInputElement>('.fresh')!.click();
    expect(changed).toHaveBeenLastCalledWith({ freshSession: false });
  });

  it('shows a limit that is not among those offered', () => {
    expect(show({ maximumRounds: 4 }).textContent).toContain('4 rounds');
  });
});

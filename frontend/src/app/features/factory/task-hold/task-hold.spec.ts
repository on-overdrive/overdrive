import { TestBed } from '@angular/core/testing';
import { describe, expect, it, vi } from 'vitest';
import { HoldReason, type Hold } from '@backend/features/workflows';
import { TaskHold } from './task-hold';

describe('TaskHold', () => {
  it('tells why the task stalled, and has it go on', () => {
    const fixture = TestBed.createComponent(TaskHold);
    const resumed = vi.fn();
    const hold: Hold = {
      taskId: 'task',
      reason: HoldReason.HoldNotTold,
      detail: 'it asks for a permission',
      since: '',
    };
    fixture.componentRef.setInput('hold', hold);
    fixture.componentInstance.resumed.subscribe(resumed);
    fixture.detectChanges();
    const host = fixture.nativeElement as HTMLElement;
    expect(host.textContent).toContain('did not get the instruction');
    expect(host.textContent).toContain('it asks for a permission');
    host.querySelector('button')!.click();
    expect(resumed).toHaveBeenCalledOnce();
  });
});

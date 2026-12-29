import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { Owner } from '@backend/features/workflows';
import { TaskMark } from './task-mark';

describe('TaskMark', () => {
  it('lights only the mark of a working task', () => {
    const fixture = TestBed.createComponent(TaskMark);
    fixture.componentRef.setInput('icon', 'play');
    fixture.componentRef.setInput('color', 'blue');
    fixture.componentRef.setInput('owner', Owner.OwnerAgent);
    fixture.detectChanges();
    const mark = fixture.nativeElement as HTMLElement;
    expect(mark.querySelector('.light')).toBeNull();

    fixture.componentRef.setInput('working', true);
    fixture.detectChanges();
    expect(mark.querySelector('app-icon')).not.toBeNull();
    const delay = parseFloat(mark.querySelector<HTMLElement>('.light')!.style.animationDelay);
    expect(delay).toBeLessThanOrEqual(0);
    expect(delay).toBeGreaterThan(-2.5);
  });
});

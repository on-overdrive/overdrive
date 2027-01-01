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

  it('widens to tell how far the tests are, in red when one fails', () => {
    const fixture = TestBed.createComponent(TaskMark);
    fixture.componentRef.setInput('icon', 'user');
    fixture.componentRef.setInput('color', 'blue');
    fixture.componentRef.setInput('owner', Owner.OwnerHuman);
    fixture.componentRef.setInput('tests', { text: '3/5', checked: 3, total: 5, failed: 0 });
    fixture.detectChanges();
    const mark = fixture.nativeElement as HTMLElement;
    expect(mark.textContent).toContain('3/5');
    expect(mark.classList).toContain('wide');
    expect(mark.style.background).toBe('blue');
    fixture.componentRef.setInput('tests', { text: '3/5', checked: 3, total: 5, failed: 1 });
    fixture.detectChanges();
    expect(mark.style.background).toContain('failed');
  });
});

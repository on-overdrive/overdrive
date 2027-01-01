import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ResizeHandle, type ResizeAxis } from './resize-handle';

describe('ResizeHandle', () => {
  afterEach(() => document.documentElement.removeAttribute('dir'));

  function show(axis: ResizeAxis) {
    const fixture = TestBed.createComponent(ResizeHandle);
    fixture.componentRef.setInput('axis', axis);
    const moved = vi.fn();
    fixture.componentInstance.moved.subscribe(moved);
    fixture.detectChanges();
    const handle = fixture.nativeElement as HTMLElement;
    document.body.append(handle);
    handle.setPointerCapture = () => undefined;
    const drag = (x: number, y: number) => {
      handle.dispatchEvent(new MouseEvent('pointerdown', { clientX: 100, clientY: 100 }));
      handle.dispatchEvent(new MouseEvent('pointermove', { clientX: 100 + x, clientY: 100 + y }));
      handle.dispatchEvent(new MouseEvent('pointerup'));
    };
    return { handle, moved, drag };
  }

  it('tells how far it went in the direction of the language', () => {
    const { moved, drag } = show('horizontal');
    drag(30, 0);
    expect(moved).toHaveBeenLastCalledWith(30);
    document.documentElement.dir = 'rtl';
    drag(30, 0);
    expect(moved).toHaveBeenLastCalledWith(-30);
  });

  it('goes down the same way in every language', () => {
    document.documentElement.dir = 'rtl';
    const { moved, drag } = show('vertical');
    drag(0, 30);
    expect(moved).toHaveBeenLastCalledWith(30);
  });

  it.each([
    ['horizontal', 'width'],
    ['vertical', 'height'],
  ] as const)('has the pill on whole pixels in the middle of a %s handle', (axis, side) => {
    const { handle } = show(axis);
    const sizeOf = (each: Element) => parseFloat(getComputedStyle(each)[side]);
    const around = (sizeOf(handle) - sizeOf(handle.querySelector('.grip')!)) / 2;
    expect(around).toBeGreaterThan(0);
    expect(around % 1).toBe(0);
  });
});

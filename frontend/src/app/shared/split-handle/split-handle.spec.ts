import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it, vi } from 'vitest';
import { SplitHandle } from './split-handle';

const moved = vi.fn();

@Component({
  imports: [SplitHandle],
  template: `<app-split-handle axis="horizontal" label="Resize it" (moved)="moved($event)" />`,
})
class Split {
  protected readonly moved = moved;
}

describe('SplitHandle', () => {
  it('tells by how many pixels it moved, and what it resizes', () => {
    const fixture = TestBed.createComponent(Split);
    fixture.detectChanges();
    const strip = (fixture.nativeElement as HTMLElement).querySelector<HTMLElement>(
      '[role="separator"]',
    )!;
    strip.setPointerCapture = () => undefined;
    expect(strip.ariaLabel ?? strip.getAttribute('aria-label')).toBe('Resize it');
    strip.dispatchEvent(new MouseEvent('pointerdown', { clientX: 100 }));
    strip.dispatchEvent(new MouseEvent('pointermove', { clientX: 130 }));
    expect(moved).toHaveBeenCalledExactlyOnceWith(30);
  });
});

import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { DeleteButton } from './delete-button';

describe('DeleteButton', () => {
  const confirmed = vi.fn();
  let fixture: ComponentFixture<DeleteButton>;
  let button: HTMLButtonElement;

  beforeEach(() => {
    vi.useFakeTimers();
    confirmed.mockReset();
    fixture = TestBed.createComponent(DeleteButton);
    fixture.componentRef.setInput('label', 'Delete the stage');
    fixture.componentInstance.confirmed.subscribe(confirmed);
    fixture.detectChanges();
    button = fixture.nativeElement.querySelector('button');
  });
  afterEach(() => vi.useRealTimers());

  function pressAfter(milliseconds: number): void {
    vi.advanceTimersByTime(milliseconds);
    button.click();
    fixture.detectChanges();
  }
  const text = () => button.textContent!.trim();

  it('deletes on a second press only', () => {
    expect(text()).toBe('Delete the stage');
    pressAfter(0);
    expect(text()).toBe('Click again to delete');
    expect(confirmed).not.toHaveBeenCalled();
    pressAfter(1000);
    expect(confirmed).toHaveBeenCalledOnce();
    expect(text()).toBe('Delete the stage');
  });

  it('does not take a double click for a confirmation', () => {
    pressAfter(0);
    pressAfter(100);
    expect(confirmed).not.toHaveBeenCalled();
    expect(text()).toBe('Click again to delete');
  });

  it.each([
    ['the pointer leaves', () => button.dispatchEvent(new Event('pointerleave'))],
    ['Escape', () => button.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))],
    ['a while', () => vi.advanceTimersByTime(4000)],
  ])('gives up after %s', (_case, giveUp) => {
    pressAfter(0);
    giveUp();
    fixture.detectChanges();
    expect(text()).toBe('Delete the stage');
    pressAfter(1000);
    expect(confirmed).not.toHaveBeenCalled();
  });
});

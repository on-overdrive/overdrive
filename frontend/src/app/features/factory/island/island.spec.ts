import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Island } from './island';

describe('Island', () => {
  const swapped = vi.fn();
  let host: HTMLElement;
  let grip: HTMLElement;

  beforeEach(() => swapped.mockReset());
  afterEach(() => document.documentElement.removeAttribute('dir'));

  function show(first: boolean): void {
    const fixture = TestBed.createComponent(Island);
    fixture.componentRef.setInput('label', 'Move the graph');
    fixture.componentRef.setInput('first', first);
    fixture.componentInstance.swapped.subscribe(swapped);
    fixture.detectChanges();
    host = fixture.nativeElement as HTMLElement;
    grip = host.querySelector<HTMLElement>('.grip')!;
    // No pointer is really down.
    grip.setPointerCapture = () => undefined;
    vi.spyOn(host, 'getBoundingClientRect').mockReturnValue({ left: 0, right: 500 } as DOMRect);
  }
  const point = (type: string, clientX: number) =>
    grip.dispatchEvent(new MouseEvent(type, { clientX, button: 0 }));
  const press = (key: string) => grip.dispatchEvent(new KeyboardEvent('keydown', { key }));

  it('swaps once dropped onto the other, and not in its own place', () => {
    show(true);
    point('pointermove', 900);
    point('pointerup', 900);
    point('pointerdown', 250);
    point('pointermove', 400);
    point('pointerup', 400);
    expect(swapped).not.toHaveBeenCalled();
    point('pointerdown', 250);
    point('pointermove', 600);
    point('pointerup', 600);
    expect(swapped).toHaveBeenCalledOnce();
  });

  it('follows the pointer with its grip, and is not moved at all otherwise', () => {
    const fixture = TestBed.createComponent(Island);
    fixture.componentRef.setInput('label', 'Move the graph');
    fixture.detectChanges();
    const island = fixture.nativeElement as HTMLElement;
    const moved = [...island.querySelectorAll<HTMLElement>('.grip, .content')];
    const shifts = () => moved.map((each) => each.style.translate || 'none');
    // Even a move of nothing would place the lists opened in it from its corner.
    expect(shifts()).toEqual(['none', 'none']);
    moved[0].setPointerCapture = () => undefined;
    moved[0].dispatchEvent(new MouseEvent('pointerdown', { clientX: 100, button: 0 }));
    moved[0].dispatchEvent(new MouseEvent('pointermove', { clientX: 130 }));
    fixture.detectChanges();
    expect(shifts()).toEqual(['30px', '30px']);
    moved[0].dispatchEvent(new MouseEvent('pointerup', { clientX: 130 }));
    fixture.detectChanges();
    expect(shifts()).toEqual(['none', 'none']);
  });

  it('shows the six dots of a handle', () => {
    show(true);
    // dots-six in the Phosphor font.
    expect(grip.textContent!.trim()).toBe('\u{e794}');
  });

  it('shows the cursor of the panes over its grip, and over the whole window while carried', () => {
    const fixture = TestBed.createComponent(Island);
    fixture.componentRef.setInput('label', 'Move the graph');
    document.body.append(fixture.nativeElement as HTMLElement);
    fixture.detectChanges();
    const handle = (fixture.nativeElement as HTMLElement).querySelector<HTMLElement>('.grip')!;
    handle.setPointerCapture = () => undefined;
    const everywhere = () => document.documentElement.classList.contains('moving');
    // Not "grab": the graph under it has it already, so nothing would change.
    expect(getComputedStyle(handle).cursor).toBe('move');
    expect(everywhere()).toBe(false);
    for (const end of ['pointerup', 'pointercancel']) {
      handle.dispatchEvent(new MouseEvent('pointerdown', { clientX: 100, button: 0 }));
      fixture.detectChanges();
      expect(everywhere()).toBe(true);
      handle.dispatchEvent(new MouseEvent(end));
      fixture.detectChanges();
      expect(everywhere()).toBe(false);
    }
    handle.dispatchEvent(new MouseEvent('pointerdown', { clientX: 100, button: 0 }));
    fixture.detectChanges();
    fixture.destroy();
    expect(everywhere()).toBe(false);
  });

  it('stays when the drag is interrupted', () => {
    show(true);
    point('pointerdown', 250);
    point('pointermove', 600);
    point('pointercancel', 600);
    point('pointerup', 600);
    expect(swapped).not.toHaveBeenCalled();
  });

  it('swaps with the arrow key that leads to the other', () => {
    show(true);
    press('ArrowLeft');
    expect(swapped).not.toHaveBeenCalled();
    press('ArrowRight');
    expect(swapped).toHaveBeenCalledOnce();
    document.documentElement.dir = 'rtl';
    press('ArrowLeft');
    expect(swapped).toHaveBeenCalledTimes(2);
  });
});

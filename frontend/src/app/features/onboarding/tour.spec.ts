import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Tour } from './tour';
import { TOUR_STEPS } from './tour-steps';
import { TourStore } from './tour-store';

describe('Tour', () => {
  let fixture: ComponentFixture<Tour>;
  let store: { close: ReturnType<typeof vi.fn> };
  const anchor = document.createElement('button');

  const host = () => fixture.nativeElement as HTMLElement;
  const title = () => host().querySelector('h2')?.textContent;
  const next = async () => {
    host().querySelector<HTMLButtonElement>('.primary')!.click();
    await fixture.whenStable();
  };

  beforeEach(async () => {
    store = { close: vi.fn() };
    anchor.dataset['tour'] = 'add-project';
    anchor.getBoundingClientRect = () => new DOMRect(20, 30, 26, 26);
    document.body.append(anchor);
    TestBed.configureTestingModule({ providers: [{ provide: TourStore, useValue: store }] });
    fixture = TestBed.createComponent(Tour);
    await fixture.whenStable();
  });

  afterEach(() => anchor.remove());

  it('lights the button of the step, or tells where to find it', async () => {
    expect(host().querySelector<HTMLElement>('.spotlight')?.style.top).toBe('30px');
    expect(host().querySelector('.hidden-hint')).toBeNull();
    await next();
    expect(host().querySelector('.spotlight')).toBeNull();
    expect(host().querySelector('.hidden-hint')?.textContent).toBe(TOUR_STEPS[1].whenHidden);
  });

  it('goes through every step, then closes', async () => {
    for (const step of TOUR_STEPS) {
      expect(title()).toBe(step.title);
      expect(store.close).not.toHaveBeenCalled();
      await next();
    }
    expect(store.close).toHaveBeenCalledOnce();
  });

  it('closes on Escape', () => {
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
    expect(store.close).toHaveBeenCalledOnce();
  });
});

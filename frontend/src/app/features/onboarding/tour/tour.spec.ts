import { signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ProjectsStore } from '@core/workspace/projects-store';
import { Tour } from './tour';
import { TOUR_STEPS } from '../tour-steps';
import { TourStore } from '../tour-store';

describe('Tour', () => {
  let fixture: ComponentFixture<Tour>;
  let store: { close: ReturnType<typeof vi.fn> };
  const anchor = document.createElement('button');
  const mainArea = document.createElement('app-main-area');
  const sidebar = document.createElement('app-sidebar');

  const host = () => fixture.nativeElement as HTMLElement;
  const title = () => host().querySelector('.card h2')?.textContent;
  const next = async () => {
    host().querySelector<HTMLButtonElement>('.card .primary')!.click();
    await fixture.whenStable();
  };

  beforeEach(async () => {
    // No backend answers here.
    vi.spyOn(globalThis, 'fetch').mockReturnValue(new Promise(() => undefined));
    store = { close: vi.fn() };
    anchor.dataset['tour'] = 'add-project';
    anchor.getBoundingClientRect = () => new DOMRect(20, 30, 26, 26);
    mainArea.getBoundingClientRect = () => new DOMRect(0, 50, 600, 400);
    sidebar.innerHTML = '<div class="projects"></div>';
    sidebar.firstElementChild!.getBoundingClientRect = () => new DOMRect(0, 50, 260, 400);
    document.body.append(anchor, mainArea, sidebar);
    TestBed.configureTestingModule({
      providers: [
        { provide: TourStore, useValue: store },
        { provide: ProjectsStore, useValue: { projects: signal([]), visible: signal([]) } },
      ],
    });
    fixture = TestBed.createComponent(Tour);
    await fixture.whenStable();
  });

  afterEach(() => {
    anchor.remove();
    mainArea.remove();
    sidebar.remove();
    vi.restoreAllMocks();
  });

  it('lights the button of the step', () => {
    expect(host().querySelector<HTMLElement>('.spotlight')?.style.top).toBe('30px');
    expect(host().querySelector('app-tour-sample')).toBeNull();
    expect(host().querySelector('.hidden-hint')).toBeNull();
  });

  it('shows a sample of what is not on screen, and tells where to find it', async () => {
    for (const step of TOUR_STEPS.slice(1)) {
      await next();
      const sample = host().querySelector('app-tour-sample')!;
      expect(sample.hasAttribute('inert')).toBe(true);
      expect(sample.querySelector(`[data-tour="${step.anchor}"]`)).not.toBeNull();
      expect(host().querySelector('.hidden-hint')?.textContent).toBe(step.whenHidden);
    }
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

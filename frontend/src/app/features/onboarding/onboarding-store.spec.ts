import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { OnboardingStore } from './onboarding-store';
import { TourStore } from './tour-store';

describe('OnboardingStore', () => {
  const offer = vi.fn();
  const host = window as unknown as { _wails?: unknown };
  const runtime = host._wails;

  beforeEach(() => {
    offer.mockClear();
    TestBed.configureTestingModule({
      providers: [
        { provide: ProjectsStore, useValue: {} },
        { provide: TasksStore, useValue: {} },
        { provide: TourStore, useValue: { offer } },
      ],
    });
  });

  afterEach(() => {
    host._wails = runtime;
    vi.restoreAllMocks();
  });

  it('offers the tour once the setup of a first launch ends', async () => {
    host._wails = runtime ?? {};
    const answers = [false, []];
    vi.spyOn(globalThis, 'fetch').mockImplementation(() =>
      Promise.resolve(Response.json(answers.shift() ?? null)),
    );
    const store = TestBed.inject(OnboardingStore);
    await store.start();
    expect(store.open()).toBe(true);
    expect(offer).not.toHaveBeenCalled();
    await store.finish();
    expect(offer).toHaveBeenCalledOnce();
  });

  it('does not offer it after a setup opened on demand', async () => {
    vi.spyOn(globalThis, 'fetch').mockImplementation(() => Promise.resolve(Response.json(null)));
    const store = TestBed.inject(OnboardingStore);
    store.show();
    await store.finish();
    expect(offer).not.toHaveBeenCalled();
  });
});

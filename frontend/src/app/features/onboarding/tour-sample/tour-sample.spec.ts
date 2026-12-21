import { ErrorHandler } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { TourSample } from './tour-sample';
import type { TourAnchor } from '../tour-steps';

const AREA = { top: 0, left: 0, width: 900, height: 600 };

describe('TourSample', () => {
  const host = window as unknown as { _wails?: unknown };
  const runtime = host._wails;
  const requests: string[] = [];
  const handleError = vi.fn();

  beforeEach(() => {
    // As in the application, where the stores do reach the backend.
    host._wails = runtime ?? {};
    requests.length = 0;
    handleError.mockClear();
    vi.spyOn(globalThis, 'fetch').mockImplementation((_, options) => {
      requests.push(String(options?.body ?? ''));
      return Promise.resolve(Response.json(null));
    });
    TestBed.configureTestingModule({
      providers: [{ provide: ErrorHandler, useValue: { handleError } }],
    });
  });

  afterEach(() => {
    host._wails = runtime;
    vi.restoreAllMocks();
  });

  const cases: { anchor: TourAnchor; screen: string; text: string }[] = [
    { anchor: 'new-worktree', screen: 'app-project-group', text: 'feat/save-the-cart' },
    { anchor: 'run', screen: 'app-workspace-tabs', text: 'Claude Code' },
    { anchor: 'review', screen: 'app-code-review', text: 'cart.spec.ts' },
    { anchor: 'pull-requests', screen: 'app-pull-request-board', text: 'pay with a gift card' },
  ];
  for (const { anchor, screen, text } of cases) {
    it(`shows the real screen of ${anchor}, without telling the backend of the sample`, async () => {
      const fixture = TestBed.createComponent(TourSample);
      fixture.componentRef.setInput('anchor', anchor);
      fixture.componentRef.setInput('withoutProject', true);
      fixture.componentRef.setInput('sidebar', AREA);
      fixture.componentRef.setInput('main', AREA);
      await fixture.whenStable();
      const element = fixture.nativeElement as HTMLElement;
      expect(element.querySelector(screen)?.textContent).toContain(text);
      expect(element.querySelector(`[data-tour="${anchor}"]`)).not.toBeNull();
      expect(requests.filter((body) => /tour-sample|my-shop/.test(body))).toEqual([]);
      expect(handleError).not.toHaveBeenCalled();
    });
  }
});

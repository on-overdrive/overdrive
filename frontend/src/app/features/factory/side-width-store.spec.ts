import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { SIDE_WIDTH, SideWidthStore } from './side-width-store';

describe('SideWidthStore', () => {
  beforeEach(() => localStorage.clear());

  it('widens to the left within limits, and is kept', () => {
    const store = TestBed.inject(SideWidthStore);
    store.resize(-100);
    TestBed.tick();
    TestBed.resetTestingModule();
    const later = TestBed.inject(SideWidthStore);
    expect(later.width()).toBe(SIDE_WIDTH.default + 100);
    later.resize(5000);
    expect(later.width()).toBe(SIDE_WIDTH.minimum);
    later.reset();
    expect(later.width()).toBe(SIDE_WIDTH.default);
  });
});

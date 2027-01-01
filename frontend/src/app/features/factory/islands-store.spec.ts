import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { IslandsStore, SIDE_WIDTH } from './islands-store';

describe('IslandsStore', () => {
  beforeEach(() => localStorage.clear());
  afterEach(() => document.documentElement.removeAttribute('dir'));

  it('widens the panel to the left within limits, and keeps it', () => {
    const store = TestBed.inject(IslandsStore);
    store.resize(-100);
    TestBed.tick();
    TestBed.resetTestingModule();
    const later = TestBed.inject(IslandsStore);
    expect(later.sideWidth()).toBe(SIDE_WIDTH.default + 100);
    later.resize(5000);
    expect(later.sideWidth()).toBe(SIDE_WIDTH.minimum);
    later.reset();
    expect(later.sideWidth()).toBe(SIDE_WIDTH.default);
  });

  it('keeps the order of the islands, and the handle follows the pointer in each', () => {
    const store = TestBed.inject(IslandsStore);
    store.swap();
    TestBed.tick();
    TestBed.resetTestingModule();
    const later = TestBed.inject(IslandsStore);
    expect(later.sideFirst()).toBe(true);
    later.resize(40);
    expect(later.sideWidth()).toBe(SIDE_WIDTH.default + 40);
    document.documentElement.dir = 'rtl';
    later.resize(40);
    expect(later.sideWidth()).toBe(SIDE_WIDTH.default);
  });
});

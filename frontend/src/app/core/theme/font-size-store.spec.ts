import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { DEFAULT_FONT_SIZE, FontSizeStore } from './font-size-store';

const scale = () => Number(document.documentElement.style.getPropertyValue('--font-scale'));

describe('FontSizeStore', () => {
  beforeEach(() => localStorage.clear());

  it('scales the texts, and remembers the size', () => {
    const store = TestBed.inject(FontSizeStore);
    expect(scale()).toBe(1);
    store.increase();
    expect(scale()).toBeGreaterThan(1);

    TestBed.resetTestingModule();
    expect(TestBed.inject(FontSizeStore).size()).toBe(DEFAULT_FONT_SIZE + 1);
  });

  it('stops at its limits and goes back to the default', () => {
    const store = TestBed.inject(FontSizeStore);
    for (let step = 0; step < 20; step++) {
      store.increase();
    }
    expect(store.size()).toBe(16);
    expect(store.largest()).toBe(true);
    for (let step = 0; step < 20; step++) {
      store.decrease();
    }
    expect(store.size()).toBe(11);
    expect(store.smallest()).toBe(true);
    store.reset();
    expect(store.isDefault()).toBe(true);
    expect(scale()).toBe(1);
  });

  it('ignores a stored size that makes no sense', () => {
    localStorage.setItem('overdrive.font-size', 'huge');
    expect(TestBed.inject(FontSizeStore).size()).toBe(DEFAULT_FONT_SIZE);
  });
});

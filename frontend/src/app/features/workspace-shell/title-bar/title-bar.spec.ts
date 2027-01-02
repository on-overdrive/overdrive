import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { PanelsStore } from '@core/workspace/panels-store';
import { FactoryStore } from '@features/factory/factory-store';
import { maximisesOnDoubleClick, TitleBar } from './title-bar';

describe('maximisesOnDoubleClick', () => {
  const cases = [
    { name: 'a free part of a frameless bar', frameless: true, draggable: ' drag', expected: true },
    { name: 'a button of a frameless bar', frameless: true, draggable: 'no-drag', expected: false },
    { name: 'a bar the system frames', frameless: false, draggable: 'drag', expected: false },
  ];
  for (const testCase of cases) {
    it(`${testCase.expected ? 'maximises' : 'leaves'} the window on ${testCase.name}`, () => {
      expect(maximisesOnDoubleClick(testCase.frameless, testCase.draggable)).toBe(
        testCase.expected,
      );
    });
  }
});

describe('the factory button', () => {
  const covered = signal(false);

  beforeEach(() => {
    covered.set(false);
    TestBed.configureTestingModule({
      providers: [{ provide: FactoryStore, useValue: { covered } }],
    });
  });

  afterEach(() => localStorage.clear());

  it('has Escape for shortcut only when the key leaves the factory', async () => {
    const panels = TestBed.inject(PanelsStore);
    panels.factoryEnabled.set(true);
    const fixture = TestBed.createComponent(TitleBar);
    const shortcut = async () => {
      await fixture.whenStable();
      const button = (fixture.nativeElement as HTMLElement).querySelector('[aria-label="Factory"]');
      return button!.getAttribute('aria-keyshortcuts');
    };

    expect(await shortcut()).toBeNull();
    panels.toggleFactory();
    expect(await shortcut()).toBe('Escape');
    covered.set(true);
    expect(await shortcut()).toBeNull();
  });
});

import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { I18nStore } from './i18n-store';
import { ARABIC } from './translations/arabic';
import { CHINESE } from './translations/chinese';
import { FRENCH } from './translations/french';
import { SPANISH } from './translations/spanish';

const placeholders = (text: string) =>
  [...text.matchAll(/\{\w+\}/g)].map((match) => match[0]).sort();

/** Waits for the dictionary of the chosen language. */
async function loaded(store: I18nStore, text: string): Promise<void> {
  TestBed.tick();
  for (let attempt = 0; attempt < 50 && store.t(text) === text; attempt++) {
    await new Promise((resolve) => setTimeout(resolve, 10));
  }
}

describe('I18nStore', () => {
  beforeEach(() => {
    localStorage.clear();
    TestBed.resetTestingModule();
  });
  // The specs share one page: the next ones would read from right to left.
  afterEach(() => {
    TestBed.resetTestingModule();
    localStorage.clear();
    document.documentElement.removeAttribute('dir');
    document.documentElement.removeAttribute('lang');
  });

  it('translates and fills the placeholders', async () => {
    const store = TestBed.inject(I18nStore);
    store.choose('fr');
    await loaded(store, 'Connected as {account}');
    expect(store.t('Connected as {account}', { account: 'ada' })).toBe('Connecté en tant que ada');
  });

  it('shows the English text when no translation exists', () => {
    const store = TestBed.inject(I18nStore);
    store.choose('es');
    expect(store.t('{name} is a new text', { name: 'This' })).toBe('This is a new text');
  });

  it('remembers the language and lays Arabic out right to left', () => {
    TestBed.inject(I18nStore).choose('ar');
    TestBed.resetTestingModule();
    const store = TestBed.inject(I18nStore);
    expect(store.language()).toBe('ar');
    TestBed.tick();
    expect(document.documentElement.dir).toBe('rtl');
  });

  it('keeps the placeholders of every translation', () => {
    for (const dictionary of [FRENCH, SPANISH, CHINESE, ARABIC]) {
      for (const [english, translated] of Object.entries(dictionary)) {
        expect(placeholders(translated), english).toEqual(placeholders(english));
      }
    }
  });
});

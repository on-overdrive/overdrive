import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { ARABIC } from '@shared/i18n/translations/arabic';
import { CHINESE } from '@shared/i18n/translations/chinese';
import { FRENCH } from '@shared/i18n/translations/french';
import { SPANISH } from '@shared/i18n/translations/spanish';
import { HiddenSubmodulesNote } from './hidden-submodules-note';

describe('HiddenSubmodulesNote', () => {
  beforeEach(() => localStorage.clear());

  it('tells what is missing, in every language', async () => {
    const fixture = TestBed.createComponent(HiddenSubmodulesNote);
    await fixture.whenStable();
    const text = (fixture.nativeElement as HTMLElement).textContent.trim();
    expect(text).toContain('Edits inside submodules are not shown');
    for (const dictionary of [ARABIC, CHINESE, FRENCH, SPANISH]) {
      expect(dictionary[text]).toBeTruthy();
    }
  });
});

import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import { Combobox, matchingOptions } from './combobox';
import { modelOptions } from './model-options';

const MODELS = modelOptions(['opus', 'claude-opus-5-6', 'claude-opus-5', 'claude-sonnet-5-6']);

describe('matchingOptions', () => {
  it.each([
    ['', ['opus', 'claude-opus-5-6', 'claude-opus-5', 'claude-sonnet-5-6']],
    ['Opus 5.6', ['claude-opus-5-6']],
    ['5.6', ['claude-opus-5-6', 'claude-sonnet-5-6']],
    ['opus-5', ['claude-opus-5-6', 'claude-opus-5']],
    ['gemini', []],
  ])('finds the models of "%s"', (query, expected) => {
    expect(matchingOptions(MODELS, query).map((option) => option.value)).toEqual(expected);
  });
});

describe('Combobox', () => {
  it('chooses the value typed in full over a longer one before it', async () => {
    const fixture = TestBed.createComponent(Combobox);
    fixture.componentRef.setInput('options', MODELS);
    fixture.componentRef.setInput('value', '');
    await fixture.whenStable();
    const field = (fixture.nativeElement as HTMLElement).querySelector('input')!;
    field.value = 'claude-opus-5';
    field.dispatchEvent(new Event('input'));
    field.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }));
    expect(fixture.componentInstance.value()).toBe('claude-opus-5');
  });
});

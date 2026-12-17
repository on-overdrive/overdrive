import { describe, expect, it } from 'vitest';
import { insertAtCursor, putBefore, replaceBeforeCursor } from './composer-field';

function fieldWith(value: string, cursor = value.length): HTMLTextAreaElement {
  const field = document.createElement('textarea');
  field.value = value;
  field.setSelectionRange(cursor, cursor);
  return field;
}

describe('the edits of the composer field', () => {
  it('replaces the trigger being completed and keeps what follows', () => {
    const field = fieldWith('look at @sr and more', 11);

    replaceBeforeCursor(field, 8, '@src/');

    expect(field.value).toBe('look at @src/ and more');
    expect(field.selectionStart).toBe(13);
  });

  it('inserts with a space on each side, the cursor after it', () => {
    const field = fieldWith('see');

    insertAtCursor(field, '@a.ts');

    expect(field.value).toBe('see @a.ts ');
    expect(field.selectionStart).toBe(field.value.length);
  });

  it('puts a message back before what was written since', () => {
    const empty = fieldWith('  ');
    putBefore(empty, 'first');
    expect(empty.value).toBe('first');

    const written = fieldWith('second');
    putBefore(written, 'first');
    expect(written.value).toBe('first\nsecond');
  });
});

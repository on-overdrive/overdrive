/** Edits of the text field of the composer that keep the cursor where it belongs. */

/** Puts text in place of what lies between start and the cursor, the cursor after it. */
export function replaceBeforeCursor(field: HTMLTextAreaElement, start: number, text: string): void {
  const after = field.value.slice(field.selectionStart ?? field.value.length);
  field.value = field.value.slice(0, start) + text + after;
  const position = start + text.length;
  field.setSelectionRange(position, position);
}

/** Puts text where the cursor is, with a space on each side. */
export function insertAtCursor(field: HTMLTextAreaElement, inserted: string): void {
  const start = field.selectionStart ?? field.value.length;
  const before = field.value.slice(0, start);
  const after = field.value.slice(field.selectionEnd ?? start);
  const spacer = before === '' || /\s$/.test(before) ? '' : ' ';
  field.value = `${before}${spacer}${inserted} ${after}`;
  const position = before.length + spacer.length + inserted.length + 1;
  field.setSelectionRange(position, position);
}

/** Puts a message before what the field holds, on a line of its own. */
export function putBefore(field: HTMLTextAreaElement, message: string): void {
  field.value = field.value.trim() === '' ? message : `${message}\n${field.value}`;
}

/** The field grows with its text, up to its maximum height. */
export function fitHeight(field: HTMLTextAreaElement): void {
  field.style.height = 'auto';
  field.style.height = `${field.scrollHeight}px`;
}

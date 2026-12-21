import { describe, expect, it } from 'vitest';
import { sentAtLabel } from './chat-message/chat-message';

describe('sentAtLabel', () => {
  it('writes the date and the hour of a message', () => {
    const label = sentAtLabel('2026-12-16T14:32:00', 'en');
    expect(label).toContain('2026');
    expect(label).toContain('2:32');
  });

  it('is empty for a message without a date', () => {
    expect(sentAtLabel('', 'en')).toBe('');
    expect(sentAtLabel('0001-01-01T00:00:00Z', 'en')).toBe('');
    expect(sentAtLabel('not a date', 'en')).toBe('');
  });
});

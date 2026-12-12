import { beforeEach, describe, expect, it } from 'vitest';
import { StatusBarItemsStore } from './status-bar-items-store';

describe('StatusBarItemsStore', () => {
  beforeEach(() => localStorage.clear());

  it('shows everything at first', () => {
    expect(new StatusBarItemsStore().hidden().size).toBe(0);
  });

  it('remembers the hidden items until they are shown again', () => {
    const items = new StatusBarItemsStore();
    items.toggle('ports');
    items.toggle('usage');
    items.toggle('usage');
    expect([...new StatusBarItemsStore().hidden()]).toEqual(['ports']);
    items.showAll();
    expect(new StatusBarItemsStore().isShown('ports')).toBe(true);
  });

  it.each(['not json', '{"ports":true}', '["removed"]'])('ignores %s in storage', (stored) => {
    localStorage.setItem('overdrive.status-bar.hidden', stored);
    expect(new StatusBarItemsStore().hidden().size).toBe(0);
  });
});

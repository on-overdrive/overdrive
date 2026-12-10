import { describe, expect, it } from 'vitest';
import { arrangeTabs, moveTab, reorderTabs } from './side-panel-tabs';

const ALL = ['changes', 'commit', 'graph', 'sessions'];

describe('arrangeTabs', () => {
  it('follows the order of the user and leaves hidden tabs out', () => {
    expect(
      arrangeTabs(ALL, { order: ['sessions', 'changes', 'commit', 'graph'], hidden: ['graph'] }),
    ).toEqual(['sessions', 'changes', 'commit']);
  });

  it('adds the tabs the arrangement does not know at the end', () => {
    expect(arrangeTabs(ALL, { order: ['graph'], hidden: [] })).toEqual([
      'graph',
      'changes',
      'commit',
      'sessions',
    ]);
  });

  it('keeps only the tabs available', () => {
    expect(arrangeTabs(['sessions'], { order: ALL, hidden: ['changes'] })).toEqual(['sessions']);
  });

  it('shows every tab rather than none', () => {
    expect(arrangeTabs(['sessions'], { order: ALL, hidden: ['sessions'] })).toEqual(['sessions']);
  });
});

describe('reorderTabs', () => {
  it('keeps the hidden tabs in place', () => {
    expect(reorderTabs(ALL, ['sessions', 'changes', 'graph'])).toEqual([
      'sessions',
      'commit',
      'changes',
      'graph',
    ]);
  });
});

describe('moveTab', () => {
  it('moves a tab before another one, or to the end', () => {
    expect(moveTab(ALL, 'sessions', 'changes')).toEqual(['sessions', 'changes', 'commit', 'graph']);
    expect(moveTab(ALL, 'changes', undefined)).toEqual(['commit', 'graph', 'sessions', 'changes']);
  });
});

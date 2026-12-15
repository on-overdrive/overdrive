import { describe, expect, it } from 'vitest';
import { searchPanelState, type SearchPanelFacts } from './search-panel-state';

const typed: SearchPanelFacts = { text: 'todo', completed: false, hasError: false, fileCount: 0 };

describe('searchPanelState', () => {
  it('is idle before anything is typed', () => {
    expect(searchPanelState({ ...typed, text: '' })).toBe('idle');
  });

  it('is searching until the latest request has answered', () => {
    expect(searchPanelState(typed)).toBe('searching');
  });

  it('is no match once the search finished with no file', () => {
    expect(searchPanelState({ ...typed, completed: true })).toBe('noMatch');
  });

  it('shows the results when files match', () => {
    expect(searchPanelState({ ...typed, completed: true, fileCount: 2 })).toBe('results');
  });

  it('puts an error before no match', () => {
    expect(searchPanelState({ ...typed, completed: true, hasError: true })).toBe('error');
  });
});

export type SearchPanelState = 'idle' | 'searching' | 'noMatch' | 'results' | 'error';

export interface SearchPanelFacts {
  readonly text: string;
  /** True once the latest request has answered, without error. */
  readonly completed: boolean;
  readonly hasError: boolean;
  readonly fileCount: number;
}

/** Tells which body the search panel shows under the query field. */
export function searchPanelState(facts: SearchPanelFacts): SearchPanelState {
  if (facts.hasError) {
    return 'error';
  }
  if (facts.text === '') {
    return 'idle';
  }
  if (facts.fileCount > 0) {
    return 'results';
  }
  return facts.completed ? 'noMatch' : 'searching';
}

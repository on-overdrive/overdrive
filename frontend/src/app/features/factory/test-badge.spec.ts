import { describe, expect, it } from 'vitest';
import { TestListState } from '@backend/features/workflows';
import { testBadge } from './test-badge';

const progress = (total: number, passed: number, failed: number, state: TestListState) =>
  testBadge({ taskId: 'task', total, passed, failed, state })?.text;

describe('testBadge', () => {
  it('counts the cases checked, and waits for those on their way', () => {
    expect(progress(5, 2, 1, TestListState.TestsWritten)).toBe('3/5');
    expect(progress(0, 0, 0, TestListState.TestsWriting)).toBe('…');
  });

  it('shows nothing without cases', () => {
    expect(progress(0, 0, 0, TestListState.TestsWritten)).toBeUndefined();
    expect(progress(0, 0, 0, TestListState.TestsFailed)).toBeUndefined();
    expect(testBadge(undefined)).toBeUndefined();
  });
});

import { TestListState, type TestProgress } from '@backend/features/workflows';

/** How far the tests of a task are, on its mark. */
export interface TestBadge {
  /** The cases checked, whatever their result, of them all. */
  text: string;
  checked: number;
  total: number;
  failed: number;
}

/** What shows while the cases are still to be written. */
const AWAITED = '…';
const AWAITED_STATES: ReadonlySet<TestListState> = new Set([
  TestListState.TestsWaiting,
  TestListState.TestsWriting,
]);

/** Returns nothing without cases, there or on their way. */
export function testBadge(progress: TestProgress | undefined): TestBadge | undefined {
  if (!progress) {
    return undefined;
  }
  const { total, failed, state } = progress;
  const checked = progress.passed + failed;
  if (total === 0) {
    return AWAITED_STATES.has(state) ? { text: AWAITED, checked, total, failed } : undefined;
  }
  return { text: `${checked}/${total}`, checked, total, failed };
}

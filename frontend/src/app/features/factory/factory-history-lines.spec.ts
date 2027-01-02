import { describe, expect, it } from 'vitest';
import { CheckResult, Mover, type MoveKind, type PastLine } from '@backend/features/workflows';
import { factoryHistoryLine } from './factory-history-lines';

const event = (id: number, files: string[] = []) => ({
  id,
  movedAt: `2026-12-01T09:0${id}`,
  files,
});
const line = (fields: Partial<PastLine>) =>
  factoryHistoryLine(
    {
      taskId: 'one',
      kind: {
        workflowId: 'simple',
        fromStage: 'Build',
        movedBy: Mover.MoverChecks,
        checks: CheckResult.CheckFailed,
      } as MoveKind,
      events: [event(1)],
      detailed: false,
      reported: false,
      ...fields,
    },
    [],
  );

describe('a line of the history of the factory', () => {
  it('has the time of what happened last, and stays the same while it repeats', () => {
    const repeated = line({ events: [event(2), event(1)] });
    expect(repeated.at).toBe('2026-12-01T09:02');
    expect(repeated.id).toBe(line({}).id);
  });

  it('unfolds when it has more to tell', () => {
    expect(line({}).detailed).toBe(false);
    expect(line({ detailed: true }).detailed).toBe(true);
    expect(line({ events: [event(2), event(1)] }).detailed).toBe(true);
    expect(line({ events: [event(1, ['a.ts'])] }).detailed).toBe(true);
  });
});

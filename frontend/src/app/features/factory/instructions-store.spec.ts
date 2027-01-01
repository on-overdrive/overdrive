import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Task } from '@backend/domain';
import { Owner, type Instruction, type Stage, type Workflow } from '@backend/features/workflows';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { ResumeGuard } from '@core/workspace/resume-guard';
import { InstructionsStore } from './instructions-store';

const task = (id: string) => ({ id, title: id }) as Task;
const stage = (fields: Partial<Stage> = {}) =>
  ({
    name: 'Review',
    owner: Owner.OwnerAgent,
    instruction: 'Look, or @Review',
    ...fields,
  }) as Stage;

const workflow = { stages: [stage()] } as Workflow;

describe('InstructionsStore', () => {
  const told: Instruction[] = [];
  const running = new Set<string>();
  const decide = vi.fn();
  const ask = vi.fn();
  const showFailure = vi.fn();
  let store: InstructionsStore;

  beforeEach(() => {
    told.length = 0;
    running.clear();
    vi.clearAllMocks();
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      const [value] = JSON.parse(String(options?.body)).args.args as [string | Instruction];
      if (typeof value === 'string') {
        return Response.json(running.has(value));
      }
      if (value.taskId === 'asking') {
        throw new Error('it asks for a permission');
      }
      told.push(value);
      return Response.json(null);
    });
    TestBed.configureTestingModule({
      providers: [
        { provide: ResumeGuard, useValue: { decide } },
        { provide: ConfirmationStore, useValue: { ask } },
        { provide: ToastStore, useValue: { show: vi.fn(), showFailure } },
      ],
    });
    store = TestBed.inject(InstructionsStore);
  });
  afterEach(() => vi.restoreAllMocks());

  it('asks before a stopped agent resumes, and only then', async () => {
    running.add('working');
    decide.mockResolvedValueOnce('startFresh').mockResolvedValueOnce('cancel');
    const missed = await store.send([task('working'), task('stopped'), task('costly')], 'Rebase');
    expect(told).toEqual([
      { taskId: 'working', message: 'Rebase', startFresh: false, stageId: '' },
      { taskId: 'stopped', message: 'Rebase', startFresh: true, stageId: '' },
    ]);
    expect(missed.map((left) => left.id)).toEqual(['costly']);
  });

  it('goes on with the other agents when one cannot be told', async () => {
    running.add('asking').add('working');
    const missed = await store.send([task('asking'), task('working')], 'Rebase');
    expect(missed.map((left) => left.id)).toEqual(['asking']);
    expect(told.map((instruction) => instruction.taskId)).toEqual(['working']);
    expect(showFailure).toHaveBeenCalledTimes(1);
    expect(store.sending()).toBe(false);
  });

  it('sends the instruction of a stage only once confirmed', async () => {
    running.add('moved');
    ask.mockResolvedValueOnce(false).mockResolvedValueOnce(true);
    await store.offer(task('moved'), stage(), workflow);
    expect(told).toEqual([]);
    await store.offer(task('moved'), stage(), workflow);
    expect(told.map((instruction) => instruction.message)).toEqual(['Look, or “Review”']);
  });

  it('offers nothing for a stage of the user, an end or a stage without instruction', async () => {
    await store.offer(task('moved'), stage({ owner: Owner.OwnerHuman }), workflow);
    await store.offer(task('moved'), stage({ final: true }), workflow);
    await store.offer(task('moved'), stage({ instruction: ' ' }), workflow);
    expect(ask).not.toHaveBeenCalled();
  });
});

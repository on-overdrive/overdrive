import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Task } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { FactoryStore } from './factory-store';
import { factoryTask } from './factory-task';
import { InstructionsStore } from './instructions-store';
import { TestListsStore } from './test-lists-store';
import { TestReturns } from './test-returns';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

describe('TestReturns', () => {
  const workflow = { ...workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text), id: 'simple' };
  const placement = { taskId: 'task', workflowId: 'simple', stageId: 'review', owner: '' as never };
  const entry = factoryTask({ id: 'task' } as Task, [workflow], placement)!;
  const steps: string[] = [];
  const tell = vi.fn();
  const showFailure = vi.fn();
  let returns: TestReturns;

  beforeEach(() => {
    steps.length = 0;
    showFailure.mockReset();
    tell.mockReset().mockImplementation(async () => steps.push('told') > 0);
    TestBed.configureTestingModule({
      providers: [
        {
          provide: FactoryStore,
          useValue: {
            entryOf: () => entry,
            workflows: signal([workflow]),
            putIn: () => steps.push('moved'),
          },
        },
        { provide: InstructionsStore, useValue: { tell } },
        { provide: TestListsStore, useValue: { whenSaved: async () => steps.push('saved') } },
        { provide: ToastStore, useValue: { showFailure } },
      ],
    });
    returns = TestBed.inject(TestReturns);
  });

  it('sends the work back once the last note is saved', async () => {
    expect(returns.stageOf('task')?.id).toBe('build');
    await returns.send(entry);
    expect(steps).toEqual(['saved', 'told', 'moved']);
    expect(tell).toHaveBeenCalledExactlyOnceWith(
      'task',
      expect.stringContaining('some cases fail'),
      'build',
    );
    expect(returns.sending()).toBe(false);
  });

  it('leaves the task where it is when its agent does not get it', async () => {
    tell.mockResolvedValue(false);
    await returns.send(entry);
    tell.mockRejectedValue(new Error('stopped'));
    await returns.send(entry);
    expect(steps).toEqual(['saved', 'saved']);
    expect(showFailure).toHaveBeenCalledOnce();
    expect(returns.sending()).toBe(false);
  });
});

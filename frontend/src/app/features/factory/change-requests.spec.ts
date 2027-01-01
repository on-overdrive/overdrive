import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it, vi } from 'vitest';
import type { Task } from '@backend/domain';
import { ChangeRequests } from './change-requests';
import { factoryTask } from './factory-task';
import { FactoryStore } from './factory-store';
import { workflowFrom, WORKFLOW_TEMPLATES } from './workflow-templates';

describe('ChangeRequests', () => {
  function requestFrom(template: number, stageId: string) {
    const workflow = {
      ...workflowFrom(WORKFLOW_TEMPLATES[template], (text) => text),
      id: 'workflow',
    };
    const placement = { taskId: 'task', workflowId: 'workflow', stageId, owner: '' as never };
    const entry = factoryTask({ id: 'task' } as Task, [workflow], placement);
    const putIn = vi.fn();
    TestBed.configureTestingModule({
      providers: [
        {
          provide: FactoryStore,
          useValue: { entryOf: () => entry, workflows: signal([workflow]), putIn },
        },
      ],
    });
    return { request: TestBed.inject(ChangeRequests).of('task'), putIn, entry };
  }

  it.each([
    ['Simple', 0, 'review', 'build'],
    ['Simple, already done', 0, 'done', 'build'],
    ['Plan first', 1, 'approval', 'plan'],
    ['Bug fix', 2, 'check', 'fix'],
  ])('sends a task of %s back to its agent', (_name, template, from, to) => {
    const { request, putIn, entry } = requestFrom(template, from);
    expect(request!.note).toContain('stage_finish');
    expect(request!.stageId).toBe(to);
    request!.sent();
    expect(putIn).toHaveBeenCalledExactlyOnceWith(entry, 'workflow', to);
  });

  it('leaves a task its agent works on', () => {
    expect(requestFrom(0, 'build').request).toBeUndefined();
  });
});

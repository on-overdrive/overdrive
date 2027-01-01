import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Task } from '@backend/domain';
import type { Link } from '@backend/features/workflows';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { factoryTask, type FactoryTask } from '../factory-task';
import { FactoryStore } from '../factory-store';
import { workflowFrom, WORKFLOW_TEMPLATES } from '../workflow-templates';
import { ApproveButton } from './approve-button';

const workflowOf = (index: number) => ({
  ...workflowFrom(WORKFLOW_TEMPLATES[index], (text) => text),
  id: 'workflow',
});

describe('ApproveButton', () => {
  const moveTask = vi.fn();
  let entry: FactoryTask;
  let panels: PanelsStore;

  let tests: FactoryTask['tests'];

  beforeEach(() => {
    moveTask.mockReset();
    tests = undefined;
  });

  function show(template: number, stageId: string, commented = false, link?: Link) {
    const workflow = workflowOf(template);
    if (link) {
      const archive = { ...workflow.stages![0], id: link.toStageId, name: 'Archive' };
      workflow.stages = [...workflow.stages!, archive];
      workflow.links = [...workflow.links!, link];
    }
    const placement = { taskId: 'task', workflowId: 'workflow', stageId, owner: '' as never };
    entry = { ...factoryTask({ id: 'task' } as Task, [workflow], placement)!, tests };
    TestBed.configureTestingModule({
      providers: [
        {
          provide: FactoryStore,
          useValue: { entryOf: () => entry, workflows: signal([workflow]), moveTask },
        },
      ],
    });
    panels = TestBed.inject(PanelsStore);
    panels.factoryEnabled.set(true);
    panels.toggleFactory();
    panels.openReview();
    const fixture = TestBed.createComponent(ApproveButton);
    fixture.componentRef.setInput('taskId', 'task');
    fixture.componentRef.setInput('commented', commented);
    fixture.detectChanges();
    return (fixture.nativeElement as HTMLElement).querySelector('button');
  }

  it('moves the task on, not back for changes, and returns to the factory', () => {
    show(0, 'review')!.click();
    expect(moveTask).toHaveBeenCalledExactlyOnceWith(entry, 'done');
    expect([panels.reviewOpen(), panels.factoryOpen()]).toEqual([false, true]);
  });

  it('tells what was not checked, and goes on all the same', () => {
    tests = { text: '', checked: 3, total: 5, failed: 1 };
    const button = show(0, 'review')!;
    expect(button.textContent).toContain('Not checked: 2 · Failing: 1');
    button.click();
    expect(moveTask).toHaveBeenCalledExactlyOnceWith(entry, 'done');
  });

  it('goes on rather than back when both have a condition', () => {
    show(1, 'approval')!.click();
    expect(moveTask).toHaveBeenCalledExactlyOnceWith(entry, 'build');
  });

  it('asks where to go when several stages may follow', () => {
    show(0, 'review', false, {
      fromStageId: 'review',
      toStageId: 'archive',
      condition: '',
    })!.click();
    expect(moveTask).not.toHaveBeenCalled();
    const items = TestBed.inject(ContextMenuStore).menu()!.items;
    expect(items.map((item) => item.label)).toEqual(['Done', 'Archive']);
    items[1].run!();
    expect(moveTask).toHaveBeenCalledExactlyOnceWith(entry, 'archive');
  });

  it('waits for the comments to be sent', () => {
    expect(show(0, 'review', true)!.disabled).toBe(true);
  });

  it('shows only for a task that is for the user', () => {
    expect(show(0, 'build')).toBeNull();
  });
});

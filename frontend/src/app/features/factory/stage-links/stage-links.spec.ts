import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { Owner, type Link, type Stage, type Workflow } from '@backend/features/workflows';
import { FactoryStore } from '../factory-store';
import { StageLinks } from './stage-links';

describe('StageLinks', () => {
  const back: Link = { fromStageId: 'review', toStageId: 'build', condition: 'changes' };
  const stages = [
    { id: 'build', name: 'Build', owner: Owner.OwnerAgent },
    { id: 'review', name: 'Review', owner: Owner.OwnerAgent },
    { id: 'done', name: 'Done', owner: Owner.OwnerAgent },
  ] as Stage[];
  let workflow: Workflow;

  beforeEach(() => {
    workflow = { stages, links: [back] } as Workflow;
    const store = {
      workflow: signal(workflow),
      edit: vi.fn(async (change: (edited: Workflow) => Workflow) => {
        workflow = change(workflow);
      }),
    };
    TestBed.configureTestingModule({ providers: [{ provide: FactoryStore, useValue: store }] });
  });

  function show(changes: Partial<Stage>): HTMLElement {
    const fixture = TestBed.createComponent(StageLinks);
    fixture.componentRef.setInput('stage', { ...stages[1], ...changes });
    fixture.detectChanges();
    return fixture.nativeElement as HTMLElement;
  }

  it('marks a link that sends the work back from a stage with checks', () => {
    const boxes = show({ checks: true }).querySelectorAll<HTMLInputElement>('.returns input');
    expect([...boxes].map((box) => box.checked)).toEqual([false]);
    boxes[0].click();
    expect(workflow.links).toEqual([{ ...back, returns: true }]);
  });

  it('keeps the mark when the condition changes', () => {
    workflow.links![0] = { ...back, returns: true };
    const condition = show({ checks: true }).querySelector<HTMLInputElement>('.condition input')!;
    condition.value = ' problems found ';
    condition.dispatchEvent(new Event('change'));
    expect(workflow.links).toEqual([{ ...back, condition: 'problems found', returns: true }]);
  });

  it('asks nothing of a stage without checks, or for the user', () => {
    expect(show({}).querySelector('.returns')).toBeNull();
    expect(show({ checks: true, owner: Owner.OwnerHuman }).querySelector('.returns')).toBeNull();
  });
});

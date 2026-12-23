import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workflow } from '@backend/features/workflows';
import { FactoryStore } from '../factory-store';
import { workflowFrom, WORKFLOW_TEMPLATES } from '../workflow-templates';
import { StageEditor } from './stage-editor';

describe('StageEditor', () => {
  const saved: Workflow[] = [];
  let store: FactoryStore;
  let host: HTMLElement;

  beforeEach(() => {
    saved.length = 0;
    localStorage.clear();
    vi.stubGlobal('_wails', undefined);
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      const [workflow] = JSON.parse(String(options?.body)).args.args as [Workflow];
      saved.push(workflow);
      return Response.json(workflow);
    });
    store = TestBed.inject(FactoryStore);
    store.workflows.set([{ ...workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text), id: 'simple' }]);
    store.showStage('review');
    const fixture = TestBed.createComponent(StageEditor);
    fixture.componentRef.setInput('stage', store.stage());
    fixture.detectChanges();
    host = fixture.nativeElement as HTMLElement;
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  function type(position: number, value: string): HTMLInputElement {
    const field = host.querySelectorAll<HTMLInputElement>('.text-input')[position];
    field.value = value;
    field.dispatchEvent(new Event('change'));
    return field;
  }

  it('renames the workflow and the stage, but never to nothing', () => {
    type(0, 'Mine');
    type(1, 'Look');
    expect([store.workflow()?.name, store.stage()?.name]).toEqual(['Mine', 'Look']);
    expect(type(1, '  ').value).not.toBe('  ');
    expect(store.stage()?.name).toBe('Look');
  });

  it('links the stage to another one, and unlinks it', () => {
    const targets = () =>
      store
        .workflow()!
        .links!.filter((link) => link.fromStageId === 'review')
        .map((link) => link.toStageId);
    const box = host.querySelector<HTMLInputElement>('input[type="checkbox"]')!;
    box.click();
    expect(targets()).toEqual(['done']);
    box.click();
    expect(targets()).toEqual(['done', 'build']);
  });

  it('saves the changes one after the other, the last one last', async () => {
    type(1, 'First');
    type(1, 'Second');
    await vi.waitFor(() => expect(saved).toHaveLength(2));
    expect(saved.map((workflow) => workflow.stages![1].name)).toEqual(['First', 'Second']);
  });

  it('deletes the stage and shows another', () => {
    host.querySelector<HTMLElement>('.danger')!.click();
    expect(store.stage()?.id).toBe('build');
  });
});

import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workflow } from '@backend/features/workflows';
import { FactoryStore } from '../factory-store';
import { workflowFrom, WORKFLOW_TEMPLATES } from '../workflow-templates';
import { StageEditor } from './stage-editor';

describe('StageEditor', () => {
  const saved: Workflow[] = [];
  let store: FactoryStore;
  let fixture: ComponentFixture<StageEditor>;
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
    fixture = TestBed.createComponent(StageEditor);
    fixture.componentRef.setInput('stage', store.stage());
    fixture.detectChanges();
    host = fixture.nativeElement as HTMLElement;
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  function rename(value: string): HTMLInputElement {
    const field = host.querySelector<HTMLInputElement>('.name')!;
    field.value = value;
    field.dispatchEvent(new Event('change'));
    return field;
  }

  it('renames the stage, but never to nothing', () => {
    rename('Look');
    expect(store.stage()?.name).toBe('Look');
    expect(rename('  ').value).not.toBe('  ');
    expect(store.stage()?.name).toBe('Look');
  });

  it('changes the icon, chosen from a list that then closes', () => {
    expect(host.querySelector('.icons')).toBeNull();
    host.querySelector<HTMLElement>('.icon')!.click();
    fixture.detectChanges();
    host.querySelector<HTMLElement>('.icons [aria-label="bug"]')!.click();
    fixture.detectChanges();
    expect(store.stage()?.icon).toBe('bug');
    expect(host.querySelector('.icons')).toBeNull();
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

  it('asks when to go to each stage only when there are several', () => {
    const fields = () => host.querySelectorAll<HTMLInputElement>('.condition input');
    expect([...fields()].map((field) => field.value)).toEqual(['changes', '']);
    expect(host.textContent).toContain('Approving a task');
    host.querySelector<HTMLInputElement>('input[type="checkbox"]')!.click();
    fixture.detectChanges();
    expect(fields()).toHaveLength(0);
  });

  it('saves the changes one after the other, the last one last', async () => {
    rename('First');
    rename('Second');
    await vi.waitFor(() => expect(saved).toHaveLength(2));
    expect(saved.map((workflow) => workflow.stages![1].name)).toEqual(['First', 'Second']);
  });

  it('deletes the stage and shows another', () => {
    const press = () => host.querySelector<HTMLElement>('.danger')!.click();
    const now = vi.spyOn(Date, 'now').mockReturnValue(1000);
    press();
    expect(store.stage()?.id).toBe('review');
    now.mockReturnValue(2000);
    press();
    expect(store.stage()?.id).toBe('build');
  });
});

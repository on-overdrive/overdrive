import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Workflow } from '@backend/features/workflows';
import { FactoryStore } from '../factory-store';
import { workflowFrom, WORKFLOW_TEMPLATES } from '../workflow-templates';
import { StageInstruction } from './stage-instruction';

describe('StageInstruction', () => {
  const workflow = signal<Workflow>(workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text));
  const edit = vi.fn();
  const changed = vi.fn();
  let host: HTMLElement;
  let field: HTMLTextAreaElement;
  let detect: () => void;

  function show(instruction: string) {
    const stage = { ...workflow().stages![0], instruction };
    TestBed.configureTestingModule({
      providers: [{ provide: FactoryStore, useValue: { workflow, edit } }],
    });
    const fixture = TestBed.createComponent(StageInstruction);
    fixture.componentRef.setInput('stage', stage);
    fixture.componentInstance.changed.subscribe(changed);
    detect = () => fixture.detectChanges();
    detect();
    host = fixture.nativeElement as HTMLElement;
    field = host.querySelector('textarea')!;
  }
  function type(text: string) {
    field.value = text;
    field.setSelectionRange(text.length, text.length);
    field.dispatchEvent(new Event('input'));
    detect();
  }
  function press(key: string) {
    field.dispatchEvent(new KeyboardEvent('keydown', { key, cancelable: true }));
    detect();
  }
  const options = () =>
    [...host.querySelectorAll('[role="option"]')].map((option) =>
      option.lastChild!.textContent!.trim(),
    );

  beforeEach(() => vi.clearAllMocks());

  it('completes the mention of another stage, saved once left', () => {
    const [, review, done] = workflow().stages!.map((stage) => stage.name);
    show('');
    type('Send it to @');
    expect(options()).toEqual([review, done]);
    press('ArrowDown');
    press('Enter');
    expect(field.value).toBe(`Send it to @${done} `);
    expect(options()).toEqual([]);
    field.dispatchEvent(new Event('blur'));
    expect(changed).toHaveBeenCalledExactlyOnceWith(`Send it to @${done}`);
  });

  it('closes the list with Escape', () => {
    show('');
    type('@');
    press('Escape');
    expect(options()).toEqual([]);
    expect(field.value).toBe('@');
  });

  it('offers to link a stage mentioned that no link leads to', () => {
    const [, review, done] = workflow().stages!;
    show(`To @${review.name} or @${done.name}`);
    const buttons = host.querySelectorAll<HTMLElement>('.unlinked button');
    expect(buttons).toHaveLength(1);
    buttons[0].click();
    const edited = edit.mock.calls[0][0](workflow()) as Workflow;
    expect(edited.links!.at(-1)).toEqual({
      fromStageId: 'build',
      toStageId: 'done',
      condition: '',
    });
  });
});

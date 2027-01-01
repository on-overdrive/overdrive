import { signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Task } from '@backend/domain';
import {
  Owner,
  TestListState,
  TestResult,
  type TestCase,
  type TestList as List,
} from '@backend/features/workflows';
import { AgentsStore } from '@core/workspace/agents-store';
import { factoryTask, type FactoryTask } from '../factory-task';
import { TestListsStore } from '../test-lists-store';
import { TestReturns } from '../test-returns';
import { workflowFrom, WORKFLOW_TEMPLATES } from '../workflow-templates';
import { TestList } from './test-list';

const simple = { ...workflowFrom(WORKFLOW_TEMPLATES[0], (text) => text), id: 'simple' };
const entryIn = (stageId: string, owner = Owner.$zero): FactoryTask =>
  factoryTask({ id: 'task' } as Task, [simple], {
    taskId: 'task',
    workflowId: 'simple',
    stageId,
    owner,
  })!;
const test = (id: number, result = TestResult.$zero) =>
  ({ id, action: `Do ${id}`, expected: `See ${id}`, result, before: '', note: '' }) as TestCase;

describe('TestList', () => {
  const list = signal<List | undefined>(undefined);
  const store = {
    listOf: () => list(),
    read: vi.fn(),
    write: vi.fn(),
    add: vi.fn(async () => true),
  };
  const returns = {
    stageOf: () => simple.stages![0],
    send: vi.fn(),
    sending: signal(false),
  };
  let fixture: ComponentFixture<TestList>;

  beforeEach(() => {
    [store.read, store.write, store.add, returns.send].forEach((mock) => mock.mockClear());
    TestBed.configureTestingModule({
      providers: [
        { provide: TestListsStore, useValue: store },
        { provide: TestReturns, useValue: returns },
        { provide: AgentsStore, useValue: { displayName: () => 'Codex' } },
      ],
    });
  });

  function show(entry: FactoryTask, fields: Partial<List>): string {
    list.set({
      taskId: 'task',
      state: TestListState.$zero,
      writer: 'codex',
      writtenAt: '',
      nothingToTest: '',
      problem: '',
      cases: [],
      ...fields,
    });
    fixture = TestBed.createComponent(TestList);
    fixture.componentRef.setInput('entry', entry);
    fixture.detectChanges();
    return (fixture.nativeElement as HTMLElement).textContent!.replace(/\s+/g, ' ');
  }
  function press(label: string): void {
    const buttons = [...(fixture.nativeElement as HTMLElement).querySelectorAll('button')];
    buttons.find((button) => button.textContent!.includes(label))!.click();
    fixture.detectChanges();
  }

  it('tells who wrote the cases and how far the user is', () => {
    const cases = [test(1, TestResult.TestPassed), test(2, TestResult.TestFailed), test(3)];
    const text = show(entryIn('review'), { state: TestListState.TestsWritten, cases });
    expect(store.read).toHaveBeenCalledExactlyOnceWith('task');
    expect(text).toContain('Checked: 2 of 3');
    expect(text).toContain('Failing: 1');
    expect(text).toContain('Written by Codex, which did not do the work: it may have missed cases');
    press('Send the failing cases to Implementation');
    expect(returns.send).toHaveBeenCalledOnce();
  });

  it('sends nothing back without a failing case', () => {
    const cases = [test(1, TestResult.TestPassed)];
    expect(show(entryIn('review'), { state: TestListState.TestsWritten, cases })).not.toContain(
      'Send the failing cases',
    );
  });

  it('tells why there is nothing to test, or no list, and can try again', () => {
    expect(
      show(entryIn('review'), { state: TestListState.TestsWritten, nothingToTest: 'Only tests' }),
    ).toContain('Nothing to test by hand, says Codex: Only tests');
    expect(
      show(entryIn('review'), { state: TestListState.TestsFailed, problem: 'not installed' }),
    ).toContain('The cases could not be written: not installed');
    press('Write the cases again');
    expect(store.write).toHaveBeenCalledExactlyOnceWith('task');
    expect(show(entryIn('review'), { state: TestListState.TestsWriting })).not.toContain(
      'Write the cases',
    );
  });

  it('shows nothing where nobody tests, and only what was tested to an agent', () => {
    expect(show(entryIn('build'), {})).toBe('');
    const cases = [test(1, TestResult.TestFailed)];
    const text = show(entryIn('build'), { state: TestListState.TestsWritten, cases });
    expect(text).toContain('Do 1');
    expect((fixture.nativeElement as HTMLElement).querySelector('button')).toBeNull();
    // Waiting for a merge, the task is with the user in the stage of the agent.
    expect(show(entryIn('build', Owner.OwnerHuman), { cases })).toContain('Add a case');
  });

  it('adds a case of the user', async () => {
    show(entryIn('review'), {});
    press('Add a case');
    const [action, expected] = (fixture.nativeElement as HTMLElement).querySelectorAll('textarea');
    action.value = 'Pay by card';
    press('Save');
    expect(store.add).not.toHaveBeenCalled();
    expected.value = 'A receipt';
    press('Save');
    expect(store.add).toHaveBeenCalledExactlyOnceWith('task', {
      action: 'Pay by card',
      expected: 'A receipt',
    });
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect((fixture.nativeElement as HTMLElement).querySelector('textarea')).toBeNull();
    });
  });
});

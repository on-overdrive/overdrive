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
    write: vi.fn(async () => true),
    lookForChanges: vi.fn(),
    add: vi.fn(async () => true),
  };
  let fixture: ComponentFixture<TestList>;

  beforeEach(() => {
    [store.read, store.write, store.add, store.lookForChanges].forEach((mock) => mock.mockClear());
    TestBed.configureTestingModule({
      providers: [
        { provide: TestListsStore, useValue: store },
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
      failedAt: '0001-01-01T00:00:00Z',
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
    expect(text).toContain('Written by Codex: it may have missed cases');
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

  it('tells calmly that there is nothing to test yet, and looks again on the way back', () => {
    const text = show(entryIn('review'), { state: TestListState.TestsUnchanged });
    expect(text).toContain('This branch has no change to test yet');
    expect(text).not.toContain('Write the cases');
    expect(text).toContain('Add a case');
    expect((fixture.nativeElement as HTMLElement).querySelector('.problem')).toBeNull();
    expect(store.lookForChanges).toHaveBeenCalledExactlyOnceWith('task');
    window.dispatchEvent(new Event('focus'));
    expect(store.lookForChanges).toHaveBeenCalledTimes(2);
    list.update((shown) => ({ ...shown!, state: TestListState.TestsWritten }));
    fixture.detectChanges();
    window.dispatchEvent(new Event('focus'));
    expect(store.lookForChanges).toHaveBeenCalledTimes(2);
  });

  it('shows that it tries again, then when it failed', async () => {
    vi.useFakeTimers();
    const failed = { state: TestListState.TestsFailed, problem: 'git is not there' };
    const before = show(entryIn('review'), { ...failed, failedAt: '2026-12-01T09:00:05Z' });
    const time = () => (fixture.nativeElement as HTMLElement).querySelector('.problem time');
    expect(time()!.textContent).toMatch(/:00:05/);
    press('Write the cases again');
    const button = [...(fixture.nativeElement as HTMLElement).querySelectorAll('button')].find(
      (each) => each.textContent!.includes('Writing the cases…'),
    )!;
    expect(button.getAttribute('aria-disabled')).toBe('true');
    expect(time()).toBeNull();
    button.click();
    // It failed at once, which shows a moment later.
    list.update((shown) => ({ ...shown!, failedAt: '2026-12-01T09:00:06Z' }));
    await vi.advanceTimersByTimeAsync(600);
    fixture.detectChanges();
    expect(time()).toBeNull();
    await vi.advanceTimersByTimeAsync(200);
    fixture.detectChanges();
    expect(time()!.textContent).toMatch(/:00:06/);
    expect(store.write).toHaveBeenCalledOnce();
    expect(before).toContain('git is not there');
    vi.useRealTimers();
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

  it('folds the cases of a finished task, unless some are left', () => {
    const cases = [test(1, TestResult.TestPassed)];
    const done = entryIn('done');
    expect(show(done, { cases })).not.toContain('Do 1');
    press('Cases to test');
    expect((fixture.nativeElement as HTMLElement).textContent).toContain('Do 1');
    const tests = { text: '0/1', total: 1, checked: 1, failed: 1 };
    expect(show({ ...done, tests }, { cases })).toContain('Do 1');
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

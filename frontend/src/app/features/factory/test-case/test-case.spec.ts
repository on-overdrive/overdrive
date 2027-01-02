import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { TestAuthor, TestResult, type TestCase as Case } from '@backend/features/workflows';
import { TestListsStore } from '../test-lists-store';
import { TestCase } from './test-case';

describe('TestCase', () => {
  const store = {
    check: vi.fn(async () => true),
    edit: vi.fn(),
    remove: vi.fn(),
    addScreenshot: vi.fn(),
    removeScreenshot: vi.fn(),
    screenshot: vi.fn(async () => 'data:image/png;base64,aGk='),
  };
  let fixture: ComponentFixture<TestCase>;
  let host: HTMLElement;
  let given: Case;

  beforeEach(() => {
    Object.values(store).forEach((mock) => mock.mockClear());
    TestBed.configureTestingModule({ providers: [{ provide: TestListsStore, useValue: store }] });
  });

  function show(fields: Partial<Case>, editable = true): void {
    given = {
      id: 2,
      action: 'Remove the last item',
      expected: 'The discount goes away',
      author: TestAuthor.AuthorAgent,
      result: TestResult.$zero,
      before: TestResult.$zero,
      kept: false,
      note: '',
      screenshots: [],
      ...fields,
    };
    fixture = TestBed.createComponent(TestCase);
    fixture.componentRef.setInput('taskId', 'task');
    fixture.componentRef.setInput('test', given);
    fixture.componentRef.setInput('editable', editable);
    fixture.detectChanges();
    host = fixture.nativeElement as HTMLElement;
  }
  /** The words of an element, without the glyphs of its icons. */
  const label = (element: Element) => element.textContent!.replace(/\p{Co}/gu, '').trim();
  const box = () => host.querySelector<HTMLInputElement>('input[type="checkbox"]')!;
  const fails = () => host.querySelector<HTMLButtonElement>('.fails')!;
  const note = () => host.querySelector<HTMLTextAreaElement>('textarea');
  function type(text: string): void {
    note()!.value = text;
    note()!.dispatchEvent(new Event('input'));
  }

  it('ticks a case, unticks it, and marks it failing', () => {
    show({});
    box().click();
    expect(store.check).toHaveBeenLastCalledWith('task', 2, 'passed', '');
    box().click();
    expect(store.check).toHaveBeenLastCalledWith('task', 2, '', '');
    expect(note()).toBeNull();
    fails().click();
    expect(store.check).toHaveBeenLastCalledWith('task', 2, 'failed', '');
  });

  it('reports a failure, then tells it fails and how to take that back', () => {
    show({});
    const button = fails();
    expect(label(button)).toBe('Report a failure');
    expect(button.title).toBe('Report a failure');
    fixture.componentRef.setInput('test', { ...given, result: TestResult.TestFailed });
    fixture.detectChanges();
    // The same button, which keeps the focus.
    expect(fails()).toBe(button);
    expect(label(button)).toBe('Failing');
    expect(button.title).toBe('Click again to take the failure back');
    // Its label tells its state: pressed besides would say it twice.
    expect(button.hasAttribute('aria-pressed')).toBe(false);
    button.click();
    expect(store.check).toHaveBeenLastCalledWith('task', 2, '', '');
  });

  it('has its buttons after its words, which the keyboard reaches', () => {
    show({});
    const labels = [...host.querySelectorAll('.case button')].map(
      (button) => button.getAttribute('aria-label') ?? label(button),
    );
    expect(labels).toEqual(['Edit the case', 'Remove the case', 'Report a failure']);
  });

  it('tells of an older result under the words', () => {
    show({ before: TestResult.TestPassed });
    const mark = host.querySelector('.case > .mark')!;
    expect(mark.textContent).toContain('It passed before: check again');
    expect(box().getAttribute('aria-describedby')).toBe(mark.id);
    show({});
    expect(host.querySelector('.mark')).toBeNull();
    expect(box().hasAttribute('aria-describedby')).toBe(false);
  });

  it('does not stay ticked when that could not be saved', async () => {
    show({});
    store.check.mockResolvedValueOnce(false);
    box().click();
    await vi.waitFor(() => expect(box().checked).toBe(false));
  });

  it('saves the note once the field is left, or the view closes', () => {
    show({ result: TestResult.TestFailed, note: 'Old' });
    type('It stays');
    expect(store.check).not.toHaveBeenCalled();
    note()!.dispatchEvent(new Event('change'));
    expect(store.check).toHaveBeenLastCalledWith('task', 2, 'failed', 'It stays');
    type('It stays at -5');
    fixture.destroy();
    expect(store.check).toHaveBeenLastCalledWith('task', 2, 'failed', 'It stays at -5');
    expect(store.check).toHaveBeenCalledTimes(2);
  });

  it('takes a pasted image as a screenshot, and leaves text to the field', () => {
    show({ result: TestResult.TestFailed });
    const image = new File(['pixels'], 'shot.png', { type: 'image/png' });
    const paste = (text: string) => {
      const event = new Event('paste', { cancelable: true });
      Object.assign(event, { clipboardData: { files: [image], getData: () => text } });
      note()!.dispatchEvent(event);
      return event.defaultPrevented;
    };
    expect(paste('copied cell')).toBe(false);
    expect(store.addScreenshot).not.toHaveBeenCalled();
    expect(paste('')).toBe(true);
    expect(store.addScreenshot).toHaveBeenCalledExactlyOnceWith('task', 2, image);
  });

  it('shows the screenshots, and removes one', async () => {
    show({ result: TestResult.TestFailed, screenshots: ['one.png'] });
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(host.querySelector('img')?.getAttribute('src')).toBe('data:image/png;base64,aGk=');
    });
    host.querySelector<HTMLElement>('.remove')!.click();
    expect(store.removeScreenshot).toHaveBeenCalledExactlyOnceWith('task', 2, 'one.png');
  });

  it('tells what is to check again, and what was checked before the last changes', () => {
    show({ before: TestResult.TestPassed });
    expect(box().checked).toBe(false);
    expect(host.textContent).toContain('It passed before: check again');
    show({ before: TestResult.TestFailed, note: 'It stays' });
    expect(host.textContent).toContain('It failed before: check again');
    expect(host.textContent).toContain('It stays');
    show({ result: TestResult.TestPassed, kept: true });
    expect(box().checked).toBe(true);
    expect(host.textContent).toContain('Checked before the last changes');
  });

  it('changes nothing while an agent works', () => {
    show({ result: TestResult.TestFailed, note: 'It stays' }, false);
    expect(box().disabled).toBe(true);
    expect(host.querySelector('button, textarea')).toBeNull();
    expect(host.textContent).toContain('It stays');
  });

  it('lets the user change the words of a case', () => {
    show({});
    host.querySelector<HTMLElement>('.tools button')!.click();
    fixture.detectChanges();
    note()!.value = ' Empty the cart ';
    host.querySelector<HTMLButtonElement>('[type="submit"]')!.click();
    expect(store.edit).toHaveBeenCalledExactlyOnceWith('task', 2, {
      action: 'Empty the cart',
      expected: 'The discount goes away',
    });
  });
});

import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Task } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { TaskTitle } from './task-title';

describe('TaskTitle', () => {
  const rename = vi.fn(async () => undefined);
  const showFailure = vi.fn();
  let fixture: ComponentFixture<TaskTitle>;
  const host = () => fixture.nativeElement as HTMLElement;
  const field = () => host().querySelector('input');

  beforeEach(() => {
    rename.mockReset().mockResolvedValue(undefined);
    showFailure.mockReset();
    TestBed.configureTestingModule({
      providers: [
        { provide: TasksStore, useValue: { rename } },
        { provide: ToastStore, useValue: { showFailure } },
      ],
    });
    fixture = TestBed.createComponent(TaskTitle);
    document.body.append(host());
    fixture.componentRef.setInput('task', { id: 'task', title: 'Fix login' } as Task);
    fixture.detectChanges();
    host().querySelector('button')!.click();
    fixture.detectChanges();
  });

  function press(key: string, title: string, fields: KeyboardEventInit = {}): void {
    field()!.value = title;
    field()!.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, ...fields }));
    fixture.detectChanges();
  }

  it('takes the keyboard, and saves with Enter', () => {
    expect(document.activeElement).toBe(field());
    press('Enter', ' Fix the login ');
    expect(rename).toHaveBeenCalledExactlyOnceWith('task', 'Fix the login');
    expect(field()).toBeNull();
    expect(document.activeElement).toBe(host().querySelector('button'));
  });

  it('gives up with Escape, which closes nothing else', () => {
    const closed = vi.fn();
    document.addEventListener('keydown', closed);
    press('Escape', 'Something else');
    document.removeEventListener('keydown', closed);
    expect(closed).not.toHaveBeenCalled();
    expect(field()).toBeNull();
    expect(rename).not.toHaveBeenCalled();
  });

  it('refuses an empty title, and says so', () => {
    press('Enter', '  ');
    expect(field()!.getAttribute('aria-invalid')).toBe('true');
    expect(host().querySelector('[role=alert]')!.textContent).toContain('Give the task a title');
    press('Enter', 'Fix the login');
    expect(rename).toHaveBeenCalledOnce();
  });

  it('leaves the Enter of an input method alone', () => {
    press('Enter', '修复', { isComposing: true });
    expect(field()).not.toBeNull();
    expect(rename).not.toHaveBeenCalled();
  });

  it('saves when the focus leaves, unless nothing changed or it is empty', () => {
    const leave = (title: string) => {
      field()!.value = title;
      field()!.dispatchEvent(new FocusEvent('blur'));
      fixture.detectChanges();
      host().querySelector('button')!.click();
      fixture.detectChanges();
    };
    leave('');
    leave('Fix login');
    expect(rename).not.toHaveBeenCalled();
    leave('Fix the login');
    expect(rename).toHaveBeenCalledOnce();
  });

  it('tells when the title is not saved', async () => {
    rename.mockRejectedValue(new Error('refused'));
    press('Enter', 'Fix the login');
    await vi.waitFor(() => expect(showFailure).toHaveBeenCalledOnce());
  });

  it('forgets what was typed once another task shows', () => {
    fixture.componentRef.setInput('task', { id: 'other', title: 'Add a cart' } as Task);
    fixture.detectChanges();
    expect(field()).toBeNull();
    expect(host().textContent).toContain('Add a cart');
    expect(rename).not.toHaveBeenCalled();
  });
});

import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Task } from '@backend/domain';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { DeleteTaskDialog } from './delete-task-dialog';

describe('DeleteTaskDialog', () => {
  const remove = vi.fn<(request: { force: boolean }) => Promise<void>>();

  beforeEach(() => {
    // Out of the window of the application, the dialog calls no backend.
    vi.stubGlobal('_wails', undefined);
    remove.mockReset();
    const task = { id: 'task', title: 'Login', branch: 'login', worktreePath: '/login' } as Task;
    TestBed.configureTestingModule({
      providers: [{ provide: TasksStore, useValue: { tasks: signal([task]), remove } }],
    });
    TestBed.inject(SelectionStore).openDeletion('task');
  });

  async function removeFailingWith(kind: string) {
    remove.mockRejectedValueOnce(new Error(JSON.stringify({ kind, message: 'It stays.' })));
    const fixture = TestBed.createComponent(DeleteTaskDialog);
    await fixture.whenStable();
    const element = fixture.nativeElement as HTMLElement;
    const button = () => element.querySelector<HTMLButtonElement>('.button.danger')!;
    button().click();
    await fixture.whenStable();
    expect(element.querySelector('.refusal')?.textContent).toBe('It stays.');
    return button;
  }

  it('offers to try again once the program using the worktree is closed', async () => {
    const button = await removeFailingWith('inUse');
    expect(button().textContent).toContain('Try again');
    expect(button().disabled).toBe(false);

    remove.mockResolvedValueOnce();
    button().click();
    await vi.waitFor(() =>
      expect(TestBed.inject(SelectionStore).taskIdForDeletion()).toBe(undefined),
    );
    expect(remove).toHaveBeenLastCalledWith(expect.objectContaining({ force: true }));
  });

  it('takes holding Shift to delete despite any other refusal', async () => {
    const button = await removeFailingWith('conflict');
    expect(button().textContent).toContain('Delete anyway');
    expect(button().disabled).toBe(true);
  });
});

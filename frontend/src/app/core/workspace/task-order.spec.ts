import type { Task } from '@backend/domain';
import { describe, expect, it } from 'vitest';
import { arrangeTasks } from './task-order';

const tasks = ['a', 'other', 'b', 'c'].map((id) => ({ id }) as Task);
const idsOf = (arranged: Task[]) => arranged.map((task) => task.id);

describe('arrangeTasks', () => {
  it('orders the named tasks and leaves the others in place', () => {
    expect(idsOf(arrangeTasks(tasks, ['c', 'a', 'b']))).toEqual(['c', 'other', 'a', 'b']);
  });

  it('ignores the tasks removed meanwhile', () => {
    expect(idsOf(arrangeTasks(tasks, ['b', 'gone', 'a']))).toEqual(['b', 'other', 'a', 'c']);
  });
});

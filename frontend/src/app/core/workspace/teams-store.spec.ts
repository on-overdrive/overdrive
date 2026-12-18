import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import type { Project, Task } from '@backend/domain';
import type { Bot } from '@backend/features/bots';
import { BotsStore } from './bots-store';
import { ProjectsStore } from './projects-store';
import { SelectionStore } from './selection-store';
import { TasksStore } from './tasks-store';
import { TeamsStore } from './teams-store';

const task = (id: string, fields: Partial<Task> = {}) =>
  ({
    id,
    projectId: 'overdrive',
    kind: 'worktree',
    title: id,
    leadTaskId: '',
    leadTerminalId: '',
    ...fields,
  }) as Task;

function teams(tasks: Task[], bots: Bot[] = [], selection = {}): TeamsStore {
  TestBed.configureTestingModule({
    providers: [
      { provide: TasksStore, useValue: { tasks: signal(tasks) } },
      {
        provide: BotsStore,
        useValue: {
          enabled: signal(true),
          botOfTask: (taskId: string) => bots.find((bot) => bot.taskId === taskId),
        },
      },
      { provide: SelectionStore, useValue: selection },
      {
        provide: ProjectsStore,
        useValue: { find: () => ({ name: 'overdrive', baseBranch: 'main' }) as Project },
      },
    ],
  });
  return TestBed.inject(TeamsStore);
}

describe('TeamsStore', () => {
  const lead = task('main', { kind: 'main' as Task['kind'], branch: 'main' });
  const first = task('front', { leadTaskId: 'main' });
  const second = task('back', { leadTaskId: 'main', leadTerminalId: 'main:agent:2' });

  it('tells who leads whom, and which agent of the lead', () => {
    const store = teams([lead, first, second, task('alone', { leadTaskId: 'deleted' })]);
    expect(store.membersOf(lead).map((member) => member.id)).toEqual(['front', 'back']);
    expect(store.membersOf(lead, 'main:agent').map((member) => member.id)).toEqual(['front']);
    expect(store.membersOf(lead, 'main:agent:2').map((member) => member.id)).toEqual(['back']);
    expect(store.leadOf(second)).toBe(lead);
    expect(store.leadOf(task('alone', { leadTaskId: 'deleted' }))).toBeUndefined();
    expect(store.nameOf(lead)).toBe('overdrive / main');
    expect(store.nameOf(first)).toBe('overdrive / front');
    expect(store.nameFrom(lead, first)).toBe('main');
  });

  it('names a bot that leads a task after it, and goes to the bot', () => {
    const workspace = task('bot-workspace', { kind: 'main' as Task['kind'], branch: '' });
    const led = task('report', { leadTaskId: 'bot-workspace' });
    const shown: string[] = [];
    const store = teams(
      [workspace, led],
      [{ id: 'kim', name: 'Kim', taskId: 'bot-workspace' } as Bot],
      {
        selectBot: (botId: string) => shown.push(botId),
        select: () => shown.push('a task'),
      },
    );
    expect(store.leadOf(led)).toBe(workspace);
    expect(store.nameOf(workspace)).toBe('Kim');
    expect(store.nameFrom(workspace, led)).toBe('Kim');
    store.goTo(new Event('click'), workspace);
    expect(shown).toEqual(['kim']);
  });
});

import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import type { Task } from '@backend/domain';
import {
  Act,
  BaseResult,
  CheckResult,
  Mover,
  type HistoryChoices,
  type MoveKind,
} from '@backend/features/workflows';
import { AgentsStore } from '@core/workspace/agents-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { FactoryStore } from './factory-store';
import { HistoryNames } from './history-names';

const tasks = [
  { id: 'login', title: 'Réparer l’entrée', projectId: 'shop' },
  { id: 'apart', title: 'Write 100% of_the "notes"', projectId: 'blog' },
] as Task[];
const kind = (fields: Partial<MoveKind>) =>
  ({
    workflowId: 'simple',
    fromStageId: 'build',
    fromStage: 'Build',
    toStageId: 'build',
    toStage: 'Build',
    movedBy: Mover.MoverChecks,
    checks: CheckResult.$zero,
    baseResult: BaseResult.$zero,
    act: Act.$zero,
    agent: 'claude-code',
    ...fields,
  }) as MoveKind;
const failed = kind({ checks: CheckResult.CheckFailed });
const moved = kind({ toStageId: 'qa', toStage: 'Recette', movedBy: Mover.MoverUser, agent: '' });

describe('a search in the names of the history', () => {
  let choices: HistoryChoices;
  let names: HistoryNames;

  beforeEach(async () => {
    choices = {
      taskIds: ['apart', 'gone', 'login'],
      workflowIds: ['simple'],
      agents: [],
      kinds: [failed, moved],
    };
    TestBed.configureTestingModule({
      providers: [
        {
          provide: FactoryStore,
          useValue: {
            workflows: signal([{ id: 'simple', name: 'Plan first', stages: [], links: [] }]),
            entryOf: (id: string) => (id === 'login' ? {} : undefined),
          },
        },
        { provide: TasksStore, useValue: { tasks: signal(tasks) } },
        { provide: ProjectsStore, useValue: { find: (id: string) => id && { name: `The ${id}` } } },
        { provide: AgentsStore, useValue: { displayName: () => 'Claude Code' } },
      ],
    });
    const i18n = TestBed.inject(I18nStore);
    i18n.choice.set('fr');
    names = TestBed.inject(HistoryNames);
    await expect.poll(() => i18n.t('Checks failed')).toBe('Vérifications échouées');
  });

  const found = (text: string) => {
    const { taskIds, kinds } = names.search(text, choices);
    return [...taskIds!, ...kinds!.map((each) => (each === failed ? 'failed' : 'moved'))];
  };

  it.each([
    ['a title, without its accents', "reparer l'ENTREE", ['login']],
    ['a project', 'the shop', ['login']],
    ['a task that is gone', 'supprimée', ['gone']],
    ['an event, in the language of the user', 'echouees', ['failed']],
    ['a stage', 'recette', ['moved']],
    ['who did it', 'vous', ['moved']],
    ['an agent', 'claude', ['failed']],
    ['an agent that is not known', 'inconnu', ['moved']],
    ['nothing by its English name', 'checks failed', []],
    ['what means something to a database', '100% of_the "', ['apart']],
    ['no joker', 'r%parer', []],
    ['no other joker', 'r_parer', []],
    ['nothing for spaces', '  ', []],
    ['no workflow while there is one', 'plan first', []],
  ])('finds %s', (_, text, expected) => {
    expect(found(text)).toEqual(expected);
  });

  it('finds the workflow once the lines tell it', () => {
    choices.workflowIds = ['simple', 'other'];
    expect(found('plan first')).toEqual(['failed', 'moved']);
  });
});

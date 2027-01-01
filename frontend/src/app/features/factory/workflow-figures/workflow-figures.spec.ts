import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { TokenHistory } from '@backend/features/usage';
import type { Figures, StageFigures } from '@backend/features/workflows';
import { FactoryStore } from '../factory-store';
import { ARABIC } from '../../../shared/i18n/translations/arabic';
import { CHINESE } from '../../../shared/i18n/translations/chinese';
import { FRENCH } from '../../../shared/i18n/translations/french';
import { SPANISH } from '../../../shared/i18n/translations/spanish';
import { WorkflowFigures } from './workflow-figures';

const stage = (name: string, fields: Partial<StageFigures> = {}): StageFigures => ({
  stageId: name,
  name,
  arrived: 0,
  left: 0,
  medianSeconds: 0,
  slowSeconds: 0,
  totalSeconds: 0,
  rounds: 0,
  checked: 0,
  passedFirst: 0,
  now: 0,
  oldestSeconds: 0,
  ...fields,
});

const costs = {
  conversations: [
    { day: '2026-12-01', key: 'one', total: 100, apiCost: 4 },
    { day: '2026-12-01', key: 'two', total: 100, apiCost: 2 },
    { day: '2026-12-01', key: 'other', total: 100, apiCost: 50 },
  ],
  labels: { one: { taskId: 'a' }, two: { taskId: 'b' }, other: { taskId: 'unfinished' } },
  tasks: { a: { title: 'a' }, b: { title: 'b' }, unfinished: { title: 'c' } },
} as unknown as TokenHistory;

describe('WorkflowFigures', () => {
  let figures: Figures;
  const asked: unknown[][] = [];

  beforeEach(() => {
    asked.length = 0;
    vi.stubGlobal('_wails', undefined);
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      const values: unknown[] = JSON.parse(String(options?.body)).args.args;
      if (values.length === 0) {
        return Response.json(costs);
      }
      asked.push(values);
      return Response.json(figures);
    });
    TestBed.configureTestingModule({
      providers: [
        {
          provide: FactoryStore,
          useValue: { workflow: signal({ id: 'simple' }), inWorkflow: signal([]) },
        },
      ],
    });
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });

  async function show(text: string) {
    const fixture = TestBed.createComponent(WorkflowFigures);
    const host = fixture.nativeElement as HTMLElement;
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(host.textContent).toContain(text);
    });
    return { fixture, host };
  }

  it('counts a few tasks, and gives a share of many', async () => {
    figures = {
      finishedTaskIds: ['a', 'b'],
      firstPass: 1,
      medianSeconds: 5400,
      stages: [
        stage('Build', {
          arrived: 9,
          left: 8,
          medianSeconds: 600,
          totalSeconds: 7200,
          checked: 8,
          passedFirst: 6,
        }),
        stage('Review', { now: 1, oldestSeconds: 90000, totalSeconds: 60 }),
      ],
    };
    const { fixture, host } = await show('$3.00');
    expect([...host.querySelectorAll('dd')].map((value) => value.textContent)).toEqual([
      '2',
      '1 of 2',
      '1h 30m',
      '$3.00',
    ]);
    const rows = [...host.querySelectorAll('tbody tr')];
    expect(rows[0].textContent).toContain('75%');
    expect(rows[1].textContent).toContain('1d 1h');
    expect(rows.map((row) => row.classList.contains('longest'))).toEqual([true, false]);

    expect(asked).toEqual([['simple', 30]]);
    host.querySelector<HTMLButtonElement>('.period button')!.click();
    fixture.detectChanges();
    await vi.waitFor(() => expect(asked.at(-1)).toEqual(['simple', 7]));
  });

  it('says so when no task went through', async () => {
    figures = { finishedTaskIds: [], firstPass: 0, medianSeconds: 0, stages: [stage('Build')] };
    const { host } = await show('No stats yet');
    expect(host.querySelector('table')).toBeNull();
  });

  it('is called Stats in English and in French, and as before elsewhere', () => {
    expect([FRENCH, SPANISH, CHINESE, ARABIC].map((words) => words['Stats'])).toEqual([
      'Stats',
      'Cifras',
      '数据',
      'الأرقام',
    ]);
    expect(FRENCH['No stats yet']).toBe('Pas encore de stats');
    for (const words of [FRENCH, SPANISH, CHINESE, ARABIC]) {
      expect(words['Figures'] ?? words['No figures yet']).toBeUndefined();
    }
  });
});

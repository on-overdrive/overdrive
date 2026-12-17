import { describe, expect, it } from 'vitest';
import type { BudgetReachedEvent } from '@backend/domain';
import { budgetRow, budgetTitle } from './budget-alerts';

const reached: BudgetReachedEvent = {
  taskId: 'task',
  terminalId: 'terminal',
  title: 'main',
  project: 'shop',
  spent: 5.2,
  budget: 5,
  stopped: false,
};

describe('budget alerts', () => {
  it('tells whether the agent was stopped', () => {
    expect(budgetTitle(reached)).toBe('Budget reached');
    expect(budgetTitle({ ...reached, stopped: true })).toBe('Agent stopped at its budget');
  });

  it('names the task and the amounts', () => {
    expect(budgetRow(reached, 'en')).toEqual({ label: 'shop / main', value: '$5.20 / $5.00' });
  });
});

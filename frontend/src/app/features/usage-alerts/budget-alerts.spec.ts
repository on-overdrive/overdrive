import { describe, expect, it } from 'vitest';
import type { BudgetReachedEvent } from '@backend/domain';
import { budgetDetails, budgetTitle } from './budget-alerts';

const reached: BudgetReachedEvent = {
  taskId: 'task',
  terminalId: 'terminal',
  title: 'Fix the login',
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
    expect(budgetDetails(reached, 'en')).toBe('Fix the login · $5.20 / $5.00');
    expect(budgetDetails({ ...reached, title: '' }, 'en')).toBe('$5.20 / $5.00');
  });
});

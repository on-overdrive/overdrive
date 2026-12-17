import type { BudgetReachedEvent } from '@backend/domain';
import { withProject } from './usage-alerts';

/** The title of a budget alert, in English, as the backend writes it. */
export function budgetTitle(reached: BudgetReachedEvent): string {
  return reached.stopped ? 'Agent stopped at its budget' : 'Budget reached';
}

/** The task, and what it spent of its budget. */
export function budgetRow(
  reached: BudgetReachedEvent,
  language: string,
): { label: string; value: string } {
  const money = new Intl.NumberFormat(language, { style: 'currency', currency: 'USD' });
  return {
    label: withProject(reached.project, reached.title),
    value: `${money.format(reached.spent)} / ${money.format(reached.budget)}`,
  };
}

import type { BudgetReachedEvent } from '@backend/domain';

/** The title of a budget alert, in English, as the backend writes it. */
export function budgetTitle(reached: BudgetReachedEvent): string {
  return reached.stopped ? 'Agent stopped at its budget' : 'Budget reached';
}

/** The task and the amounts: "Fix the login · $5.20 / $5.00". */
export function budgetDetails(reached: BudgetReachedEvent, language: string): string {
  const money = new Intl.NumberFormat(language, { style: 'currency', currency: 'USD' });
  const amounts = `${money.format(reached.spent)} / ${money.format(reached.budget)}`;
  return reached.title ? `${reached.title} · ${amounts}` : amounts;
}

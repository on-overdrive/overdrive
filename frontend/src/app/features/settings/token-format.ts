/** Below this amount of dollars, the cost keeps its cents. */
const MINIMUM_CENTS_AMOUNT = 100;

/** A count of tokens, short: 1.2M. */
export function compactTokens(language: string, tokens: number): string {
  return new Intl.NumberFormat(language, {
    notation: 'compact',
    maximumFractionDigits: 1,
  }).format(tokens);
}

/** An API cost in dollars, without cents past a hundred. */
export function dollars(language: string, amount: number): string {
  return new Intl.NumberFormat(language, {
    style: 'currency',
    currency: 'USD',
    maximumFractionDigits: amount < MINIMUM_CENTS_AMOUNT ? 2 : 0,
  }).format(amount);
}

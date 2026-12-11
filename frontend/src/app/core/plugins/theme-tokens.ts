/**
 * The custom properties of `styles.css` given to plugin frames, so that their
 * pages can look like the application with `var(--color-text)` and the like.
 */
const SHARED_TOKENS = [
  '--color-accent',
  '--color-accent-soft',
  '--color-accent-strong',
  '--color-active',
  '--color-background',
  '--color-border',
  '--color-border-strong',
  '--color-danger',
  '--color-field',
  '--color-hover',
  '--color-info',
  '--color-on-accent',
  '--color-selection',
  '--color-success',
  '--color-surface',
  '--color-surface-raised',
  '--color-text',
  '--color-text-muted',
  '--color-text-strong',
  '--color-text-subtle',
  '--color-warning',
  '--font-mono',
  '--font-sans',
  '--radius-lg',
  '--radius-md',
  '--radius-sm',
  '--space-1',
  '--space-2',
  '--space-3',
  '--space-4',
  '--space-5',
  '--space-6',
  '--space-7',
  '--space-8',
  '--text-xs',
  '--text-sm',
  '--text-base',
  '--text-md',
  '--text-lg',
  '--text-xl',
] as const;

/** Reads the values of the shared tokens on screen now. */
export function readThemeTokens(): Record<string, string> {
  const style = getComputedStyle(document.documentElement);
  return Object.fromEntries(
    SHARED_TOKENS.map((name) => [name, style.getPropertyValue(name).trim()]).filter(
      ([, value]) => value !== '',
    ),
  );
}

/**
 * A text as it is searched: without case nor accents, with plain spaces and
 * quotes. The backend folds the reports the same way.
 */
export function folded(text: string): string {
  return text
    .normalize('NFD')
    .replace(/\p{Mn}/gu, '')
    .replace(/[‘’]/g, "'")
    .replace(/\s/g, ' ')
    .toLowerCase();
}

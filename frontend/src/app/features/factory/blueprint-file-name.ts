const EXTENSION = '.json';

/** The name of the file of a workflow: "Bug fix" gives "bug-fix.json". */
export function blueprintFileName(workflowName: string): string {
  const name = workflowName
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()
    .replace(/[^\p{Letter}\p{Number}]+/gu, '-')
    .replace(/^-+|-+$/g, '');
  return (name || 'workflow') + EXTENSION;
}

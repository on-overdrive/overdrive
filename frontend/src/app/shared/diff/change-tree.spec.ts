import type { FileChange } from '@backend/domain';
import { changeRows } from './change-tree';

function change(path: string, additions = 1): FileChange {
  return { path, additions, deletions: 0 } as unknown as FileChange;
}

function shape(rows: ReturnType<typeof changeRows>): string[] {
  return rows.map((row) =>
    row.kind === 'folder'
      ? `${'  '.repeat(row.depth)}${row.name}/ (${row.files}, +${row.additions})`
      : `${'  '.repeat(row.depth)}${row.change.path.split('/').pop()}`,
  );
}

describe('changeRows', () => {
  const changes = [
    change('src/features/bots/service.go', 3),
    change('src/features/bots/model.go', 2),
    change('src/app/services.go'),
    change('README.md'),
  ];

  it('lays the changes out as folders before files, joining lone folders', () => {
    expect(shape(changeRows(changes, new Set()))).toEqual([
      'src/ (3, +6)',
      '  app/ (1, +1)',
      '    services.go',
      '  features/bots/ (2, +5)',
      '    model.go',
      '    service.go',
      'README.md',
    ]);
  });

  it('leaves out what a collapsed folder holds', () => {
    expect(shape(changeRows(changes, new Set(['src/features/bots'])))).toEqual([
      'src/ (3, +6)',
      '  app/ (1, +1)',
      '    services.go',
      '  features/bots/ (2, +5)',
      'README.md',
    ]);
  });
});

import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import type { Branch } from '@backend/features/sourcecontrol';
import type { MenuItem } from '@core/dialogs/context-menu-store';
import { BranchMenu } from '@core/workspace/branch-menu';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { ComparisonBase } from './comparison-base';

const BRANCHES: Branch[] = [
  { name: 'develop', remote: '', current: true, checkedOutElsewhere: false },
  { name: 'main', remote: '', current: false, checkedOutElsewhere: true },
  { name: 'feature', remote: 'origin/feature', current: false, checkedOutElsewhere: false },
];

describe('ComparisonBase', () => {
  it('offers the default base first, then the other branches, and compares with the one chosen', async () => {
    const chosen: string[] = [];
    let items: MenuItem[] = [];
    TestBed.configureTestingModule({
      providers: [
        { provide: TasksStore, useValue: { selectedTask: signal({ worktreePath: '/worktree' }) } },
        {
          provide: WorktreeChangesStore,
          useValue: {
            baseBranch: signal('develop'),
            defaultBaseBranch: signal('main'),
            chooseBaseBranch: (branch: string) => chosen.push(branch),
          },
        },
        {
          provide: BranchMenu,
          useValue: {
            open: async (
              _button: HTMLElement,
              _worktreePath: string,
              itemOf: (branch: Branch) => MenuItem | undefined,
              leading: MenuItem[],
            ) => {
              items = [...leading, ...BRANCHES.map(itemOf).filter((item) => item !== undefined)];
            },
          },
        },
      ],
    });
    const fixture = TestBed.createComponent(ComparisonBase);
    await fixture.whenStable();
    const button = (fixture.nativeElement as HTMLElement).querySelector('button');
    expect(button?.textContent).toContain('develop');

    button?.click();
    await fixture.whenStable();

    expect(items.map((item) => [item.label, item.icon, item.hint])).toEqual([
      ['main', 'branch', 'default'],
      ['develop', 'check', ''],
      ['feature', 'branch', 'origin/feature'],
    ]);
    expect(items.some((item) => item.disabled)).toBe(false);
    items[2].run?.();
    expect(chosen).toEqual(['origin/feature']);
  });
});

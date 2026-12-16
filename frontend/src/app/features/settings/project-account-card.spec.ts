import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it, vi } from 'vitest';
import type { ProjectAccount } from '@backend/features/reviews';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { ProjectAccountCard } from './project-account-card';

const PROJECT_ACCOUNT: ProjectAccount = {
  projectId: 'api',
  repository: { provider: 'github', host: 'github.com', owner: 'acme', name: 'api', url: '' },
  chosenId: '',
  used: { id: 'work', login: 'ada-at-work' },
  options: [
    { id: 'work', login: 'ada-at-work' },
    { id: 'home', login: 'ada' },
  ],
};

describe('ProjectAccountCard', () => {
  const setProjectAccount = vi.fn().mockResolvedValue(undefined);

  async function create(accounts: ProjectAccount[]) {
    const project = (id: string) => ({ id, name: id, avatarColor: '', avatarLetter: '' });
    TestBed.configureTestingModule({
      providers: [
        {
          provide: ReviewsStore,
          useValue: {
            configuration: signal({ accounts: [] }),
            projectAccounts: () => Promise.resolve(accounts),
            setProjectAccount,
          },
        },
        {
          provide: ProjectsStore,
          useValue: { visible: signal([project('api'), project('website')]) },
        },
      ],
    });
    const fixture = TestBed.createComponent(ProjectAccountCard);
    await fixture.whenStable();
    return { fixture, host: fixture.nativeElement as HTMLElement };
  }

  it('is hidden while no project has a choice', async () => {
    const { host } = await create([]);
    expect(host.hidden).toBe(true);
  });

  it('tells the account found, and saves the one chosen', async () => {
    const { fixture, host } = await create([PROJECT_ACCOUNT]);
    expect(host.hidden).toBe(false);
    expect([...host.querySelectorAll('.row-label')].map((row) => row.textContent)).toEqual(['api']);
    const trigger = host.querySelector<HTMLButtonElement>('button.trigger')!;
    expect(trigger.textContent).toContain('Automatic (ada-at-work)');
    trigger.click();
    await fixture.whenStable();
    host.querySelectorAll<HTMLElement>('[role=option]')[2].click();
    await fixture.whenStable();
    expect(setProjectAccount).toHaveBeenCalledWith('api', 'home');
  });
});

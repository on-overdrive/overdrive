import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { describe, expect, it, vi } from 'vitest';
import type { GitSettingChange, ProjectAccount } from '@backend/features/reviews';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { ProjectAccountCard } from './project-account-card';

const PROJECT_ACCOUNT: ProjectAccount = {
  projectId: 'api',
  repository: { provider: 'github', host: 'github.com', owner: 'acme', name: 'api', url: '' },
  chosenId: '',
  used: { id: 'work', login: 'ada-at-work', email: '' },
  options: [
    { id: 'work', login: 'ada-at-work', email: '' },
    { id: 'home', login: 'ada', email: '' },
  ],
  commitEmail: 'ada@home.example',
};

describe('ProjectAccountCard', () => {
  const setProjectAccount = vi.fn().mockResolvedValue(undefined);
  const ask = vi.fn();

  async function create(accounts: ProjectAccount[], changes: GitSettingChange[] = []) {
    setProjectAccount.mockClear();
    ask.mockReset();
    const project = (id: string) => ({ id, name: id, avatarColor: '', avatarLetter: '' });
    TestBed.configureTestingModule({
      providers: [
        {
          provide: ReviewsStore,
          useValue: {
            configuration: signal({ accounts: [] }),
            projectAccounts: () => Promise.resolve(accounts),
            setProjectAccount,
            identityChanges: () => Promise.resolve(changes),
          },
        },
        { provide: ConfirmationStore, useValue: { ask } },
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

  async function chooseHome(fixture: { whenStable(): Promise<unknown> }, host: HTMLElement) {
    host.querySelector<HTMLButtonElement>('button.trigger')!.click();
    await fixture.whenStable();
    host.querySelectorAll<HTMLElement>('[role=option]')[2].click();
    await fixture.whenStable();
  }

  it('asks before replacing git settings the repository sets itself', async () => {
    const change = { key: 'user.email', current: 'ada@home.example', next: 'ada@acme.example' };
    const { fixture, host } = await create([PROJECT_ACCOUNT], [change]);
    ask.mockResolvedValue(false);
    await chooseHome(fixture, host);
    expect(ask).toHaveBeenCalledWith(
      expect.objectContaining({
        message: expect.stringContaining('ada@home.example → ada@acme.example'),
      }),
    );
    expect(setProjectAccount).not.toHaveBeenCalled();
  });

  it('warns when an automatic project commits with another email than its account', async () => {
    const used = { ...PROJECT_ACCOUNT.used, email: 'ada@acme.example' };
    const { host } = await create([{ ...PROJECT_ACCOUNT, used }]);
    expect(host.querySelector('.warning')?.textContent).toContain('ada@home.example');
  });

  it('does not warn when the emails match, whatever their case', async () => {
    const used = { ...PROJECT_ACCOUNT.used, email: 'Ada@Home.example' };
    const { host } = await create([{ ...PROJECT_ACCOUNT, used }]);
    expect(host.querySelector('.warning')).toBeNull();
  });
});

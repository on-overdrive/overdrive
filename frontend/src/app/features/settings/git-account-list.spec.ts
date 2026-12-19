import { signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { GitAccount } from '@backend/features/reviews';
import { ConnectionsStore } from '@core/integrations/connections-store';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { GitAccountList } from './git-account-list';
import { GIT_SERVER_FIELDS } from './git-server-settings';

const account = (id: string, login: string): GitAccount => ({
  id,
  provider: 'github',
  siteUrl: '',
  login,
  hasToken: true,
  identity: { name: '', email: '', sshKey: '' },
});

describe('GitAccountList', () => {
  const accounts = signal<GitAccount[]>([]);
  const lends = signal(false);
  const saveAccount = vi.fn();
  const removeAccount = vi.fn();
  const testAccount = vi.fn();
  const saveAccountIdentity = vi.fn();
  const suggestIdentity = vi.fn();
  let fixture: ComponentFixture<GitAccountList>;
  let host: HTMLElement;

  beforeEach(() => {
    accounts.set([]);
    lends.set(false);
    saveAccount.mockReset().mockResolvedValue(undefined);
    testAccount.mockReset().mockResolvedValue('ada');
    removeAccount.mockReset().mockResolvedValue(undefined);
    saveAccountIdentity.mockReset().mockResolvedValue(undefined);
    suggestIdentity.mockReset().mockResolvedValue({ name: 'Ada Work', email: '', sshKey: '' });
    const reviews = {
      accountsOf: () => accounts(),
      lendsLogin: () => lends(),
      saveAccount,
      removeAccount,
      saveAccountIdentity,
      suggestIdentity,
    };
    const connections = {
      test: () => Promise.resolve('ada'),
      testAccount,
    };
    TestBed.configureTestingModule({
      providers: [
        { provide: ReviewsStore, useValue: reviews },
        { provide: ConnectionsStore, useValue: connections },
        { provide: SSHConnectionsStore, useValue: { keysDirectory: () => Promise.resolve('') } },
      ],
    });
    fixture = TestBed.createComponent(GitAccountList);
    fixture.componentRef.setInput('server', 'github');
    fixture.componentRef.setInput('fields', GIT_SERVER_FIELDS.github);
    host = fixture.nativeElement as HTMLElement;
  });

  const cards = () => [...host.querySelectorAll('app-connection-card')];
  const button = (parent: Element, text: string) =>
    [...parent.querySelectorAll('button')].find((item) => item.textContent?.trim().endsWith(text));
  const type = (card: Element, text: string) => {
    const input = card.querySelector<HTMLInputElement>('input[type=password]')!;
    input.value = text;
    input.dispatchEvent(new Event('input'));
  };

  const rows = () => [...host.querySelectorAll('app-git-account-row')];

  it('offers the form at once without an account', async () => {
    await fixture.whenStable();
    expect(cards()).toHaveLength(1);
    expect(rows()).toHaveLength(0);
    expect(host.textContent).toContain('Add as many as you need');
  });

  it('lists the login a command line lends, with the button to add another', async () => {
    lends.set(true);
    await fixture.whenStable();
    expect(rows()).toHaveLength(1);
    expect(rows()[0].textContent).toContain('ada');
    expect(rows()[0].textContent).toContain('Through the GitHub CLI login');
    expect(button(rows()[0], 'Edit')).toBeUndefined();
    expect(cards()).toHaveLength(0);
    expect(button(host, 'Add an account')).toBeDefined();
  });

  it('offers the form when the command line is logged out', async () => {
    lends.set(true);
    testAccount.mockRejectedValue(new Error('logged out'));
    await fixture.whenStable();
    expect(rows()).toHaveLength(0);
    expect(cards()).toHaveLength(1);
  });

  it('lists an account once when the command line lends it too', async () => {
    lends.set(true);
    accounts.set([account('work', 'Ada')]);
    await fixture.whenStable();
    expect(rows()).toHaveLength(1);
    expect(button(rows()[0], 'Edit')).toBeDefined();
  });

  it('adds an account next to the saved ones', async () => {
    accounts.set([account('work', 'ada-at-work')]);
    await fixture.whenStable();
    expect(cards()).toHaveLength(0);
    button(host, 'Add an account')!.click();
    await fixture.whenStable();
    type(cards()[0], 'secret');
    await fixture.whenStable();
    button(cards()[0], 'Save')!.click();
    await fixture.whenStable();
    expect(saveAccount).toHaveBeenCalledWith({
      id: '',
      provider: 'github',
      siteUrl: '',
      token: 'secret',
    });
    expect(cards()).toHaveLength(0);
  });

  it('tells which account fails', async () => {
    testAccount.mockImplementation((_server: string, id: string) =>
      id === 'work' ? Promise.reject(new Error('refused')) : Promise.resolve('ada'),
    );
    accounts.set([account('work', 'ada-at-work'), account('home', 'ada')]);
    await fixture.whenStable();
    expect(rows().map((row) => row.querySelector('.status')?.textContent?.trim())).toEqual([
      'Connection failed',
      'Connected',
    ]);
    expect(rows()[0].textContent).toContain('refused');
  });

  it('keeps what is typed when the accounts are read again', async () => {
    accounts.set([account('work', '')]);
    await fixture.whenStable();
    button(rows()[0], 'Edit')!.click();
    await fixture.whenStable();
    const site = cards()[0].querySelector<HTMLInputElement>('input.text-input')!;
    site.value = 'https://github.acme.com';
    site.dispatchEvent(new Event('input'));
    await fixture.whenStable();
    accounts.set([account('work', 'ada-at-work'), account('home', 'ada')]);
    await fixture.whenStable();
    expect(site.value).toBe('https://github.acme.com');
  });

  it('removes only the account edited', async () => {
    accounts.set([account('work', 'ada-at-work'), account('home', 'ada')]);
    await fixture.whenStable();
    button(rows()[1], 'Edit')!.click();
    await fixture.whenStable();
    button(cards()[0], 'Disconnect')!.click();
    await fixture.whenStable();
    expect(removeAccount).toHaveBeenCalledExactlyOnceWith('home');
  });

  it('fills the identity from the server, keeping what it does not give, and saves it', async () => {
    accounts.set([
      {
        ...account('work', 'ada-at-work'),
        identity: { name: '', email: 'ada@acme.example', sshKey: '' },
      },
    ]);
    await fixture.whenStable();
    button(rows()[0], 'Edit')!.click();
    await fixture.whenStable();
    const identity = host.querySelector('app-git-account-identity')!;
    button(identity, 'Fill from GitHub')!.click();
    await fixture.whenStable();
    const [name, email] = [...identity.querySelectorAll<HTMLInputElement>('input')];
    expect(name.value).toBe('Ada Work');
    expect(email.value).toBe('ada@acme.example');
    button(identity, 'Save')!.click();
    await fixture.whenStable();
    expect(saveAccountIdentity).toHaveBeenCalledExactlyOnceWith('work', {
      name: 'Ada Work',
      email: 'ada@acme.example',
      sshKey: '',
    });
  });
});

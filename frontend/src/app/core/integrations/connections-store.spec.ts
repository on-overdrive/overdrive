import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ConnectionsStore } from './connections-store';
import { JiraStore } from './jira-store';
import { LinearStore } from './linear-store';
import { ReviewsStore } from './reviews-store';

const nothing = () => ({
  accounts: [] as { id: string; provider: string; hasToken: boolean }[],
  commandLineTools: { github: false, gitlab: false },
  jenkins: { siteUrl: '', hasToken: false },
  sonar: { hasToken: false },
});

describe('ConnectionsStore', () => {
  const testConnection = vi.fn();
  const testServer = vi.fn();
  const testAccount = vi.fn();
  const configuration = signal(nothing());
  let store: ConnectionsStore;

  beforeEach(() => {
    testConnection.mockReset();
    testServer.mockReset();
    testAccount.mockReset();
    configuration.set(nothing());
    TestBed.configureTestingModule({
      providers: [
        {
          provide: ReviewsStore,
          useValue: {
            configuration,
            testConnection,
            testServer,
            testAccount,
            accountsOf: (server: string) =>
              configuration().accounts.filter((account) => account.provider === server),
          },
        },
        { provide: JiraStore, useValue: { connected: signal(false) } },
        {
          provide: LinearStore,
          useValue: {
            connected: signal(true),
            testConnection: () => Promise.resolve({ displayName: 'Ada', organization: 'Acme' }),
          },
        },
      ],
    });
    store = TestBed.inject(ConnectionsStore);
  });

  it('counts a saved token until a test fails', async () => {
    configuration.set({ ...nothing(), sonar: { hasToken: true } });
    expect([...store.connected()]).toEqual(['sonar', 'linear']);
    testConnection.mockRejectedValue(new Error('expired'));
    await store.testAll();
    expect([...store.connected()]).toEqual(['linear']);
  });

  it('counts the login of a command line only once it works', async () => {
    configuration.set({ ...nothing(), commandLineTools: { github: true, gitlab: false } });
    expect(store.connected().has('github')).toBe(false);
    testServer.mockResolvedValue('ada');
    await store.testAll();
    expect(store.connected().has('github')).toBe(true);
  });

  it('follows the latest test, whichever ends last', async () => {
    configuration.set({ ...nothing(), sonar: { hasToken: true } });
    let failFirst: (error: Error) => void = () => undefined;
    testConnection.mockReturnValueOnce(new Promise((_resolve, reject) => (failFirst = reject)));
    testConnection.mockResolvedValueOnce('ada');
    const first = store.test('sonar').catch(() => undefined);
    await store.test('sonar');
    failFirst(new Error('old token'));
    await first;
    expect(store.connected().has('sonar')).toBe(true);
  });

  it('keeps a server connected while another of its accounts may work', async () => {
    const account = (id: string) => ({ id, provider: 'github', hasToken: true });
    testAccount.mockRejectedValue(new Error('expired'));
    configuration.set({ ...nothing(), accounts: [account('work'), account('home')] });
    await expect(store.testAccount('github', 'work')).rejects.toThrow('expired');
    expect(store.connected().has('github')).toBe(true);
    configuration.set({ ...nothing(), accounts: [account('work')] });
    await expect(store.testAccount('github', 'work')).rejects.toThrow('expired');
    expect(store.connected().has('github')).toBe(false);
  });

  it('names the account, with its organization on Linear', async () => {
    expect(await store.test('linear')).toBe('Ada (Acme)');
  });
});

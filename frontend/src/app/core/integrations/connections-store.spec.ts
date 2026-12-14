import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ConnectionsStore } from './connections-store';
import { JiraStore } from './jira-store';
import { LinearStore } from './linear-store';
import { ReviewsStore } from './reviews-store';

const nothing = () => ({
  github: { hasToken: false, cliInstalled: false },
  gitlab: { hasToken: false, cliInstalled: false },
  gitea: { siteUrl: '', hasToken: false },
  jenkins: { siteUrl: '', hasToken: false },
  sonar: { hasToken: false },
});

describe('ConnectionsStore', () => {
  const testConnection = vi.fn();
  const configuration = signal(nothing());
  let store: ConnectionsStore;

  beforeEach(() => {
    testConnection.mockReset();
    configuration.set(nothing());
    TestBed.configureTestingModule({
      providers: [
        { provide: ReviewsStore, useValue: { configuration, testConnection } },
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
    configuration.set({ ...nothing(), github: { hasToken: false, cliInstalled: true } });
    expect(store.connected().has('github')).toBe(false);
    testConnection.mockResolvedValue('ada');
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

  it('names the account, with its organization on Linear', async () => {
    expect(await store.test('linear')).toBe('Ada (Acme)');
  });
});

import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it } from 'vitest';
import { AgentWork } from '@backend/domain';
import type { Catalog } from '@backend/features/agents';
import type { TokenHistory } from '@backend/features/usage';
import { AgentWorkOptions } from './agent-work-options/agent-work-options';
import { TokenCacheCard } from './token-cache-card/token-cache-card';
import { TokenTaskCosts } from './token-task-costs/token-task-costs';

const history: TokenHistory = {
  days: [
    {
      day: '2026-12-02',
      model: 'opus',
      tokens: {
        input: 0,
        output: 10,
        cacheCreation: 25,
        cacheRead: 75,
        total: 110,
        apiCost: 9,
        unpricedTokens: 0,
      },
    },
  ],
  projects: [],
  tools: [],
  conversations: [{ day: '2026-12-02', key: 'one', total: 110, apiCost: 9 }],
  cacheRebuilds: [{ day: '2026-12-02', key: 'expired', total: 2000, apiCost: 1.5, calls: 3 }],
  labels: { one: { title: 'One', project: '', taskId: 'login' } },
  tasks: {
    login: {
      title: 'Fix the login',
      main: false,
      pullRequest: { number: 7, url: '', mergedAt: '2026-12-03T12:00:00Z' },
    },
  },
  readAt: '',
};

async function textOf(component: typeof TokenCacheCard | typeof TokenTaskCosts): Promise<string> {
  const fixture = TestBed.createComponent<TokenCacheCard | TokenTaskCosts>(component);
  fixture.componentRef.setInput('history', history);
  fixture.componentRef.setInput('since', '2026-12-01');
  await fixture.whenStable();
  return (fixture.nativeElement as HTMLElement).textContent!.replace(/\s+/g, ' ');
}

describe('token usage cards', () => {
  beforeEach(() => {
    localStorage.clear();
    TestBed.resetTestingModule();
  });

  it('shows the share of the cache and what the rebuilds cost', async () => {
    const text = await textOf(TokenCacheCard);
    expect(text).toContain('75%');
    expect(text).toContain('Cache expired');
    expect(text).toContain('$1.50');
    expect(text).toContain('2K tokens sent again, 3 times');
  });

  it('shows the cost of a merged pull request and of each task', async () => {
    const text = await textOf(TokenTaskCosts);
    expect(text).toContain('Merged in this range: 1.');
    expect(text).toContain('$9.00');
    expect(text).toContain('Fix the login');
    expect(text).toContain('#7 merged');
  });

  it('offers the triage only to an agent that answers questions', async () => {
    const fixture = TestBed.createComponent(AgentWorkOptions);
    const catalog = { models: ['haiku'], efforts: ['low'], answersQuestions: false };
    fixture.componentRef.setInput('catalog', catalog as unknown as Catalog);
    fixture.componentRef.setInput('choices', {
      [AgentWork.AgentWorkSchedule]: { model: 'haiku', effort: 'low' },
    });
    await fixture.whenStable();
    const element = fixture.nativeElement as HTMLElement;
    expect(element.querySelectorAll('.kind')).toHaveLength(3);
    expect(element.querySelector('app-select-menu')!.textContent).toContain('low');
    expect(element.textContent).not.toContain('Triage of changes');
  });
});

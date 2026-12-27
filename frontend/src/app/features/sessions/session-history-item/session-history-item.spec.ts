import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import type { Conversation } from '@backend/features/sessions';
import { SessionHistoryItem } from './session-history-item';

describe('SessionHistoryItem', () => {
  function textOf(conversation: Partial<Conversation>, session: object): string {
    const fixture = TestBed.createComponent(SessionHistoryItem);
    fixture.componentRef.setInput('conversation', {
      title: '',
      lastPrompt: '',
      lastActivityAt: new Date(Date.now() - 2 * 3_600_000).toISOString(),
      ...conversation,
      session: {
        providerIdentifier: 'claude-code',
        providerSessionIdentifier: 'login',
        startedAt: '2026-12-23T10:00:00Z',
        endedAt: '2026-12-23T11:00:00Z',
        exitCode: null,
        ...session,
      },
    });
    fixture.detectChanges();
    return fixture.nativeElement.querySelector('.text').textContent.replace(/\s+/g, ' ').trim();
  }

  it('tells what the conversation is about and when it was last used', () => {
    const text = textOf({ title: 'Login repair', lastPrompt: 'Now the tests' }, {});
    expect(text).toMatch(/^Login repair ?Now the tests ?2h/);
  });

  it('does not repeat a title made of the only message', () => {
    const text = textOf({ title: 'Fix the login', lastPrompt: 'Fix the login' }, { exitCode: 2 });
    expect(text).toMatch(/^Fix the login ?Failed, exit 2 ?2h/);
  });

  it('names a conversation nothing is known of', () => {
    expect(textOf({}, { endedAt: null })).toMatch(/^New conversation ?Running/);
    expect(textOf({}, {})).toMatch(/^Conversation of Dec 23/);
  });
});

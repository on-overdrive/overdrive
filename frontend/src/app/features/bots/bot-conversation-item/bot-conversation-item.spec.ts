import { TestBed } from '@angular/core/testing';
import { describe, expect, it } from 'vitest';
import type { Bot, Conversation } from '@backend/features/bots';
import { TaskStatus } from '@backend/domain';
import { BotConversationItem } from './bot-conversation-item';

describe('BotConversationItem', () => {
  it('tells when the last message was written, not when its agent last started', async () => {
    const fixture = TestBed.createComponent(BotConversationItem);
    const hoursAgo = (hours: number) => new Date(Date.now() - hours * 3_600_000).toISOString();
    fixture.componentRef.setInput('bot', { id: 'bot', name: 'Cat' } as Bot);
    fixture.componentRef.setInput('status', TaskStatus.TaskStatusIdle);
    fixture.componentRef.setInput('conversation', {
      title: 'Videos',
      terminalId: 'terminal',
      running: true,
      startedAt: hoursAgo(0),
      lastActivityAt: hoursAgo(72),
    } as Conversation);
    await fixture.whenStable();
    const details = (fixture.nativeElement as HTMLElement).querySelector('.pick .details');
    expect(details?.textContent?.trim()).toBe('3d ago');
  });
});

import { beforeEach, describe, expect, it } from 'vitest';
import { BOT_CONVERSATIONS_WIDTH, PanelsStore } from './panels-store';

describe('PanelsStore review', () => {
  beforeEach(() => localStorage.clear());

  it('makes the sidebar compact while the review is open, then puts it back', () => {
    const panels = new PanelsStore();
    panels.openReview();
    expect(panels.sidebarCompact()).toBe(true);
    panels.closeReview();
    expect(panels.sidebarCompact()).toBe(false);
    expect(localStorage.getItem('overdrive.compact-sidebar')).toBeNull();
  });

  it('leaves a sidebar that was already compact', () => {
    const panels = new PanelsStore();
    panels.toggleCompactSidebar();
    panels.openReview();
    panels.closeReview();
    expect(panels.sidebarCompact()).toBe(true);
  });

  it('keeps the sidebar the user chose during the review', () => {
    const panels = new PanelsStore();
    panels.openReview();
    panels.toggleCompactSidebar();
    panels.toggleCompactSidebar();
    panels.closeReview();
    expect(panels.sidebarCompact()).toBe(true);
  });
});

describe('PanelsStore conversations of a bot', () => {
  beforeEach(() => localStorage.clear());

  it('keeps the width from one session to the next, within its limits', () => {
    const panels = new PanelsStore();
    panels.resizeBotConversations(40);
    expect(new PanelsStore().botConversationsWidth()).toBe(BOT_CONVERSATIONS_WIDTH.default + 40);
    panels.resizeBotConversations(5000);
    expect(new PanelsStore().botConversationsWidth()).toBe(BOT_CONVERSATIONS_WIDTH.maximum);
    panels.resetBotConversations();
    expect(new PanelsStore().botConversationsWidth()).toBe(BOT_CONVERSATIONS_WIDTH.default);
  });

  it('reads widths stored before the list could be resized', () => {
    localStorage.setItem('overdrive.panel-widths', '{"sidebar":300,"sidePanel":500}');
    const panels = new PanelsStore();
    expect(panels.sidebarWidth()).toBe(300);
    expect(panels.botConversationsWidth()).toBe(BOT_CONVERSATIONS_WIDTH.default);
  });
});

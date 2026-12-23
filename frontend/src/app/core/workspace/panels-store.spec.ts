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

  it('goes back to the factory it was opened from, unless the user went elsewhere', () => {
    const panels = new PanelsStore();
    panels.factoryEnabled.set(true);
    panels.toggleFactory();
    panels.openReview();
    expect([panels.factoryOpen(), panels.reviewOpen()]).toEqual([false, true]);
    panels.closeReview();
    expect([panels.factoryOpen(), panels.reviewOpen()]).toEqual([true, false]);

    panels.openReview();
    panels.leaveReview();
    expect(panels.factoryOpen()).toBe(false);
    panels.openReview();
    panels.closeReview();
    expect(panels.factoryOpen()).toBe(false);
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

describe('PanelsStore factory', () => {
  it('shows nothing of the factory while its experiment is off', () => {
    const panels = new PanelsStore();
    panels.toggleFactory();
    expect(panels.factoryOpen()).toBe(false);
    panels.closeFactory();
    panels.factoryEnabled.set(true);
    panels.toggleFactory();
    expect(panels.factoryOpen()).toBe(true);
    panels.factoryEnabled.set(false);
    expect(panels.factoryOpen()).toBe(false);
  });

  it('shows the factory, the board or a page, one at a time', () => {
    const panels = new PanelsStore();
    panels.factoryEnabled.set(true);
    panels.openBoard();
    panels.toggleFactory();
    expect([panels.factoryOpen(), panels.boardOpen()]).toEqual([true, false]);
    panels.toggleBoard();
    expect([panels.factoryOpen(), panels.boardOpen()]).toEqual([false, true]);
    panels.toggleFactory();
    panels.openPluginPage('plugin-page:timesheets:week');
    expect(panels.factoryOpen()).toBe(false);
  });
});

describe('PanelsStore pages of plugins', () => {
  beforeEach(() => localStorage.clear());

  it('shows one page or the board at a time, and closes a page pressed again', () => {
    const panels = new PanelsStore();
    panels.openBoard();
    panels.togglePluginPage('plugin-page:timesheets:week');
    expect(panels.boardOpen()).toBe(false);
    expect(panels.pluginPage()).toBe('plugin-page:timesheets:week');
    panels.toggleBoard();
    expect(panels.pluginPage()).toBe('');
    panels.togglePluginPage('plugin-page:timesheets:week');
    panels.togglePluginPage('plugin-page:timesheets:week');
    expect(panels.pluginPage()).toBe('');
  });
});

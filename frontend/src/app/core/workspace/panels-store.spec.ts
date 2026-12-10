import { beforeEach, describe, expect, it } from 'vitest';
import { PanelsStore } from './panels-store';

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

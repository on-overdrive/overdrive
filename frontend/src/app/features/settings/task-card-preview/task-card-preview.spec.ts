import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { AgentsStore } from '@core/workspace/agents-store';
import { TASK_CARD_ITEMS, TaskCardItemsStore } from '@features/tasks/task-card-items-store';
import { TaskCardPreview } from './task-card-preview';

describe('TaskCardPreview', () => {
  beforeEach(() => {
    // Out of the window of the application, the stores call no backend.
    vi.stubGlobal('_wails', undefined);
    localStorage.clear();
    TestBed.configureTestingModule({
      providers: [{ provide: AgentsStore, useValue: { displayName: () => 'Claude Code' } }],
    });
  });

  it.each(TASK_CARD_ITEMS.map((item) => item.identifier))(
    'shows %s until it is hidden',
    async (item) => {
      const fixture = TestBed.createComponent(TaskCardPreview);
      await fixture.whenStable();
      const page = fixture.nativeElement as HTMLElement;
      const complete = page.innerHTML;
      const items = TestBed.inject(TaskCardItemsStore);

      items.toggle(item);
      await fixture.whenStable();
      expect(page.innerHTML).not.toBe(complete);
      expect(page.textContent).toContain('Guest checkout');

      items.toggle(item);
      await fixture.whenStable();
      expect(page.textContent).toContain('feature/checkout');
    },
  );
});

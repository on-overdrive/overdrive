import { signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { TaskContext } from '@backend/domain';
import { IssueTrackersStore } from '@core/integrations/issue-trackers-store';
import { ToastStore } from '@core/notifications/toast-store';
import { FactoryStore } from '@features/factory/factory-store';
import type { FactoryTask } from '@features/factory/factory-task';
import { TaskDescriptions } from '@features/factory/task-descriptions';
import { FactoryTaskContext } from './factory-task-context';

const entry = (id: string, title: string) =>
  ({ task: { id, title, branch: 'feature/login' } }) as FactoryTask;

describe('FactoryTaskContext', () => {
  const selected = signal<FactoryTask | undefined>(undefined);
  const connected = signal(true);
  const saved: TaskContext[] = [];
  let stored: Partial<TaskContext>;
  let fixture: ComponentFixture<FactoryTaskContext>;
  const element = () => fixture.nativeElement as HTMLElement;
  const button = (text: string) =>
    [...element().querySelectorAll('button')].find((found) => found.textContent?.includes(text));

  beforeEach(() => {
    vi.stubGlobal('_wails', {});
    saved.length = 0;
    connected.set(true);
    stored = { notes: 'Keep the cookie', issueDescription: 'The issue', pinnedFiles: ['a.ts'] };
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      const [value] = JSON.parse(String(options?.body)).args.args as [string | TaskContext];
      if (typeof value === 'string') {
        return Response.json({ taskId: value, ...stored });
      }
      saved.push(value);
      return Response.json(null);
    });
    TestBed.configureTestingModule({
      providers: [
        { provide: FactoryStore, useValue: { selected } },
        { provide: IssueTrackersStore, useValue: { connected } },
        { provide: ToastStore, useValue: { showFailure: vi.fn() } },
      ],
    });
  });
  afterEach(() => {
    fixture.destroy();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  async function show(chosen: FactoryTask): Promise<void> {
    selected.set(chosen);
    fixture = TestBed.createComponent(FactoryTaskContext);
    await fixture.whenStable();
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element().textContent).toMatch(/Keep the cookie|The issue/);
    });
  }

  it('shows the description of the task and its issue', async () => {
    await show(entry('1', 'WEB-44 Fix login'));
    expect(element().textContent).toContain('Keep the cookie');
    expect(element().textContent).not.toContain('The issue');
    expect(button('WEB-44')).toBeDefined();
  });

  it('shows what is known of the issue without a tracker', async () => {
    connected.set(false);
    stored.notes = '';
    await show(entry('1', 'WEB-44 Fix login'));
    expect(button('WEB-44')).toBeUndefined();
    expect(element().textContent).toContain('The issue');
  });

  it('saves the description, and nothing else of the context', async () => {
    await show(entry('1', 'Fix login'));
    const descriptions = TestBed.inject(TaskDescriptions);
    expect(descriptions.written()).toBe(true);
    descriptions.editing.set(true);
    await fixture.whenStable();
    element().querySelector('textarea')!.value = ' Drop the cookie ';
    button('Save')!.click();
    await vi.waitFor(() =>
      expect(saved).toEqual([{ taskId: '1', ...stored, notes: 'Drop the cookie' }]),
    );
    await vi.waitFor(() => {
      fixture.detectChanges();
      expect(element().textContent).toContain('Drop the cookie');
    });
  });
});

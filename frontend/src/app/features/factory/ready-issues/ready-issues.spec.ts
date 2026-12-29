import { computed, signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { InputSource, type Workflow } from '@backend/features/workflows';
import {
  IssueTrackersStore,
  type IssueTracker,
  type TrackerIssueSummary,
} from '@core/integrations/issue-trackers-store';
import { FactoryStore } from '../factory-store';
import type { FactoryTask } from '../factory-task';
import { NewTasks } from '../new-tasks';
import { ReadyIssuesStore } from '../ready-issues-store';
import { ReadyIssues } from './ready-issues';

const issue = (key: string, summary: string) =>
  ({ key, summary, type: 'Bug', priority: 'High', status: 'To Do' }) as TrackerIssueSummary;

describe('ReadyIssues', () => {
  const source = signal(InputSource.InputJira);
  const workflow = computed(
    () =>
      ({
        id: 'simple',
        stages: [],
        input: { source: source(), x: 0, y: 0 },
      }) as unknown as Workflow,
  );
  const tasks = signal<FactoryTask[]>([]);
  const projects = signal([{ id: 'web', name: 'web' }]);
  const showTask = vi.fn();
  const startIssue = vi.fn();
  const start = vi.fn();
  const ready = vi.fn();
  const search = vi.fn();
  let store: ReadyIssuesStore;
  let fixture: ComponentFixture<ReadyIssues>;

  beforeEach(() => {
    vi.resetAllMocks();
    localStorage.clear();
    source.set(InputSource.InputJira);
    tasks.set([]);
    projects.set([{ id: 'web', name: 'web' }]);
    ready.mockResolvedValue([issue('WEB-7', 'Fix the login'), issue('WEB-70', 'Light theme')]);
    TestBed.configureTestingModule({
      providers: [
        { provide: FactoryStore, useValue: { workflow, tasks, showTask } },
        {
          provide: NewTasks,
          useValue: { projects, startIssue, start, inputStage: () => undefined },
        },
        {
          provide: IssueTrackersStore,
          useValue: {
            trackers: signal<IssueTracker[]>(['jira', 'linear']),
            nameOf: () => 'Jira',
            ready,
            search,
          },
        },
      ],
    });
    store = TestBed.inject(ReadyIssuesStore);
  });

  async function open(): Promise<void> {
    store.offer();
    fixture = TestBed.createComponent(ReadyIssues);
    await fixture.whenStable();
  }
  const rows = () => [
    ...(fixture.nativeElement as HTMLElement).querySelectorAll<HTMLButtonElement>('.issue'),
  ];

  it('starts the issue clicked, then closes', async () => {
    let created = (_started: boolean) => {};
    startIssue.mockReturnValue(new Promise<boolean>((resolve) => (created = resolve)));
    await open();
    expect(rows()[0].textContent).toMatch(/Fix the login.*WEB-7.*Bug · High · To Do/s);
    rows()[0].click();
    await fixture.whenStable();
    expect(startIssue).toHaveBeenCalledExactlyOnceWith(
      projects()[0],
      expect.objectContaining({ key: 'WEB-7' }),
    );
    expect(rows().every((row) => row.disabled)).toBe(true);
    created(true);
    await vi.waitFor(() => expect(store.offered()).toBe(false));
  });

  it('stays open when nothing was started', async () => {
    startIssue.mockResolvedValue(false);
    await open();
    rows()[0].click();
    await fixture.whenStable();
    expect(store.offered()).toBe(true);
    expect(rows()[0].disabled).toBe(false);
  });

  it('shows the task already about an issue rather than start another', async () => {
    const entry = { task: { title: 'WEB-7 Fix the login' } } as FactoryTask;
    tasks.set([entry]);
    await open();
    // WEB-70 starts with the same characters, and is another issue.
    expect(store.waiting().map(({ key }) => key)).toEqual(['WEB-70']);
    rows()[0].click();
    expect(showTask).toHaveBeenCalledExactlyOnceWith(entry);
    expect(startIssue).not.toHaveBeenCalled();
    expect(store.offered()).toBe(false);
  });

  it('leaves the project to the agent, or to the one chosen, which it remembers', async () => {
    projects.set([
      { id: 'web', name: 'web' },
      { id: 'api', name: 'api' },
    ]);
    startIssue.mockResolvedValue(false);
    await open();
    rows()[0].click();
    expect(startIssue).toHaveBeenLastCalledWith(undefined, expect.anything());
    await fixture.whenStable();
    const host = fixture.nativeElement as HTMLElement;
    host.querySelector<HTMLButtonElement>('app-select-menu button')!.click();
    await fixture.whenStable();
    host.querySelectorAll<HTMLElement>('[role=option]')[2].click();
    await fixture.whenStable();
    rows()[0].click();
    expect(startIssue).toHaveBeenLastCalledWith(projects()[1], expect.anything());
    expect(localStorage.getItem('overdrive.factory-issue-project.simple')).toBe('api');
  });

  it('finds the other issues with a search', async () => {
    search.mockResolvedValue([issue('WEB-9', 'Backlog')]);
    await open();
    const field = (fixture.nativeElement as HTMLElement).querySelector('input')!;
    field.value = 'back';
    field.dispatchEvent(new Event('input'));
    await vi.waitFor(() => expect(rows()[0]?.textContent).toContain('WEB-9'));
    expect(search).toHaveBeenCalledExactlyOnceWith('jira', 'back');
  });

  it('never shows the issues of a tracker for another, and tells why it cannot read them', async () => {
    await open();
    expect(rows()).toHaveLength(2);
    source.set(InputSource.InputLinear);
    ready.mockRejectedValue(new Error('Linear is away'));
    await store.refresh();
    await fixture.whenStable();
    expect(rows()).toHaveLength(0);
    expect((fixture.nativeElement as HTMLElement).querySelector('[role=alert]')).not.toBeNull();
  });
});

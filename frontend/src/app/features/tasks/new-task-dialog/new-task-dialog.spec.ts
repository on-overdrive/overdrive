import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { IssueTrackersStore, type TrackerIssue } from '@core/integrations/issue-trackers-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { NewTaskDialog } from './new-task-dialog';

const ISSUE = { key: 'WEB-44', summary: 'Fix the login', brief: 'The brief' };

describe('NewTaskDialog', () => {
  const create = vi.fn(() => Promise.resolve());
  const readIssue = vi.fn();
  const search = vi.fn(() => Promise.resolve([ISSUE]));
  const trackers = signal<string[]>([]);

  beforeEach(() => {
    // Out of the window of the application, the dialog calls no backend.
    vi.stubGlobal('_wails', undefined);
    create.mockClear();
    readIssue.mockReset();
    trackers.set([]);
    TestBed.configureTestingModule({
      providers: [
        { provide: TasksStore, useValue: { create } },
        {
          provide: ProjectsStore,
          useValue: {
            find: (id: string) =>
              id ? { id, name: 'web', path: '/web', baseBranch: 'main' } : undefined,
          },
        },
        {
          provide: AgentsStore,
          useValue: {
            defaultProvider: () => 'claude-code',
            displayName: () => 'Claude Code',
            providers: signal([]),
            usable: signal([{ identifier: 'claude-code', supportsPrompt: true }]),
            rememberDefault: () => undefined,
          },
        },
        {
          provide: ContextProfilesStore,
          useValue: { profiles: signal([]), defaultIdentifier: signal('') },
        },
        {
          provide: IssueTrackersStore,
          useValue: {
            trackers,
            search,
            connected: signal(true),
            trackerOf: () => 'jira',
            nameOf: () => 'Jira',
            issue: readIssue,
          },
        },
      ],
    });
    TestBed.inject(SelectionStore).openNewTask('web');
  });

  /** Types the key of the issue and creates the task at once, before the lookup. */
  async function createFrom(issue: Partial<TrackerIssue> | Error): Promise<HTMLElement> {
    readIssue.mockImplementation(() =>
      issue instanceof Error ? Promise.reject(issue) : Promise.resolve({ ...ISSUE, ...issue }),
    );
    const fixture = TestBed.createComponent(NewTaskDialog);
    fixture.detectChanges();
    const element = fixture.nativeElement as HTMLElement;
    const field = element.querySelector<HTMLInputElement>('app-issue-field input')!;
    field.value = 'WEB-44';
    field.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    element.querySelector('form')!.dispatchEvent(new Event('submit'));
    await new Promise((resolve) => setTimeout(resolve));
    fixture.detectChanges();
    return element;
  }

  const question = () => TestBed.inject(ConfirmationStore).pending();
  const answer = async (confirmed: boolean) => {
    TestBed.inject(ConfirmationStore).answer(confirmed);
    await new Promise((resolve) => setTimeout(resolve));
  };

  it('asks before it creates a task on an issue assigned to someone else', async () => {
    const element = await createFrom({ assignee: 'Grace', assignedToMe: false });
    expect(element.querySelector('.taken')?.textContent).toContain('Assigned to Grace');
    expect(question()?.title).toBe('WEB-44 is assigned to Grace');
    expect(create).not.toHaveBeenCalled();

    await answer(true);
    expect(create).toHaveBeenCalledOnce();
  });

  it('creates nothing when the user changes their mind', async () => {
    await createFrom({ assignee: 'Grace', assignedToMe: false });
    await answer(false);
    expect(create).not.toHaveBeenCalled();
    expect(TestBed.inject(SelectionStore).projectIdForNewTask()).toBe('web');
  });

  it.each([
    ['assigned to the user', { assignee: 'Ada', assignedToMe: true }],
    ['assigned to no one', { assignee: '', assignedToMe: false }],
    ['its tracker cannot read', new Error('offline')],
  ])('creates the task at once on an issue %s', async (_case, issue) => {
    await createFrom(issue);
    expect(question()).toBeUndefined();
    expect(create).toHaveBeenCalledOnce();
  });

  it('has the agent start on what the user wrote when created from the factory', async () => {
    await createFrom({ assignee: '', assignedToMe: false });
    expect(create).toHaveBeenLastCalledWith(expect.objectContaining({ prompt: '' }));
    TestBed.inject(SelectionStore).openNewTask('web');
    const panels = TestBed.inject(PanelsStore);
    panels.factoryEnabled.set(true);
    panels.toggleFactory();
    await createFrom({ assignee: '', assignedToMe: false });
    expect(create).toHaveBeenLastCalledWith(
      expect.objectContaining({ prompt: expect.stringContaining('WEB-44') }),
    );
  });

  it('starts with the agent it is offered, unless it cannot', async () => {
    const chosen = { model: 'opus', effort: 'max', mode: 'plan' };
    const offer = (providerIdentifier: string) =>
      TestBed.inject(SelectionStore).openNewTask('web', { providerIdentifier, ...chosen });
    offer('claude-code');
    await createFrom({ assignee: '', assignedToMe: false });
    expect(create).toHaveBeenLastCalledWith(expect.objectContaining(chosen));
    offer('removed');
    await createFrom({ assignee: '', assignedToMe: false });
    expect(create).toHaveBeenLastCalledWith(
      expect.objectContaining({ providerIdentifier: 'claude-code', model: undefined }),
    );
  });

  it('shows the issues of the tracker it is opened for, and no other', async () => {
    trackers.set(['jira', 'linear']);
    const popovers = async () => {
      const fixture = TestBed.createComponent(NewTaskDialog);
      await fixture.whenStable();
      return (fixture.nativeElement as HTMLElement).querySelectorAll('.popover').length;
    };
    expect(await popovers()).toBe(0);
    TestBed.inject(SelectionStore).openNewTask('web', undefined, 'linear');
    expect(await popovers()).toBe(1);
    await vi.waitFor(() => expect(search).toHaveBeenCalledExactlyOnceWith('linear', ''));
  });

  it('creates the task on a new branch named after it, from the base branch', async () => {
    await createFrom({ assignee: '', assignedToMe: false });

    expect(create).toHaveBeenCalledWith(
      expect.objectContaining({
        startPoint: { kind: 'base', value: '' },
        branchName: expect.stringContaining('WEB-44'),
      }),
    );
  });
});

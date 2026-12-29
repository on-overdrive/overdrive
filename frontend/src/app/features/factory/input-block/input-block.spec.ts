import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { InputSource } from '@backend/features/workflows';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { IssueTrackersStore, type IssueTracker } from '@core/integrations/issue-trackers-store';
import { NewTasks } from '../new-tasks';
import { ReadyIssuesStore } from '../ready-issues-store';
import { InputBlock } from './input-block';

describe('InputBlock', () => {
  const trackers = signal<IssueTracker[]>([]);
  const readyIssues = { waiting: signal([{ key: 'WEB-7' }]), refresh: vi.fn(), offer: vi.fn() };
  const stage = { id: 'build' };
  const startAnywhere = vi.fn();
  const chosen = vi.fn();
  const wanted = vi.fn();
  const projects = signal([{ id: 'web' }]);

  beforeEach(() => {
    vi.clearAllMocks();
    readyIssues.waiting.set([]);
    projects.set([{ id: 'web' }]);
    TestBed.configureTestingModule({
      providers: [
        {
          provide: IssueTrackersStore,
          useValue: {
            trackers,
            nameOf: (tracker: IssueTracker) => ({ jira: 'Jira', linear: 'Linear' })[tracker],
          },
        },
        { provide: NewTasks, useValue: { startAnywhere, projects, inputStage: () => stage } },
        { provide: ReadyIssuesStore, useValue: readyIssues },
      ],
    });
  });

  function show(source: InputSource, connected: IssueTracker[]) {
    trackers.set(connected);
    const fixture = TestBed.createComponent(InputBlock);
    fixture.componentRef.setInput('source', source);
    fixture.componentInstance.sourceChosen.subscribe(chosen);
    fixture.componentInstance.projectWanted.subscribe(wanted);
    fixture.detectChanges();
    const host = fixture.nativeElement as HTMLElement;
    return {
      label: host.querySelector('.label')!.textContent,
      action: host.querySelector<HTMLButtonElement>('.button')!,
      menu: () => {
        host.querySelector<HTMLButtonElement>('.source')!.click();
        return TestBed.inject(ContextMenuStore).menu()!.items;
      },
    };
  }

  it('offers the connected trackers only, else to connect one', () => {
    const labels = (connected: IssueTracker[]) =>
      show(InputSource.InputManual, connected)
        .menu()
        .map((item) => item.label);
    expect(labels([])).toEqual(['Manual', undefined, 'Connect Jira or Linear…']);
    expect(labels(['linear'])).toEqual(['Manual', 'Linear']);
    const items = show(InputSource.InputManual, ['jira', 'linear']).menu();
    expect(items.map((item) => item.icon)).toEqual(['check', undefined, undefined]);
    items[1].run!();
    expect(chosen).toHaveBeenCalledExactlyOnceWith(InputSource.InputJira);
  });

  it('offers the issues of its tracker, and tells how many are ready', () => {
    const { label, action } = show(InputSource.InputJira, ['jira']);
    expect(label).toBe('Jira');
    expect(action.textContent).toContain('Pick a Jira issue');
    expect(readyIssues.refresh).toHaveBeenCalledOnce();
    action.click();
    expect(readyIssues.offer).toHaveBeenCalledOnce();
    expect(startAnywhere).not.toHaveBeenCalled();
    readyIssues.waiting.set([{ key: 'WEB-7' }, { key: 'WEB-8' }]);
    const ready = show(InputSource.InputJira, ['jira']).action;
    expect(ready.textContent).toContain('Ready to start: 2');
  });

  it('asks for a project first', () => {
    projects.set([]);
    const { action } = show(InputSource.InputJira, ['jira']);
    expect(action.textContent).toContain('Add a project');
    action.click();
    expect(wanted).toHaveBeenCalledOnce();
    expect(startAnywhere).not.toHaveBeenCalled();
  });

  it('writes the task by hand while its tracker is not connected', () => {
    const { label, action } = show(InputSource.InputLinear, ['jira']);
    expect(label).toBe('Linear, not connected');
    expect(action.textContent).toContain('New task');
    action.click();
    expect(startAnywhere).toHaveBeenLastCalledWith(stage);
  });
});

import { signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Project } from '@backend/domain';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { ProjectChecksStore } from '@features/project-run/project-checks-store';
import { ProjectRunStore } from '@features/project-run/project-run-store';
import { FactoryStore } from '../factory-store';
import { IssueProjects } from '../issue-projects';
import { NewTasks } from '../new-tasks';
import { ProjectChecks } from './project-checks';

const project = (id: string) => ({ id, name: id }) as Project;

describe('ProjectChecks', () => {
  const projects = signal<Project[]>([]);
  const inWorkflow = signal<{ task: { projectId: string } }[]>([]);
  const issues = signal<Project | undefined>(undefined);
  const menu = { openBelow: vi.fn() };
  let fixture: ComponentFixture<ProjectChecks>;

  beforeEach(() => {
    projects.set([project('api'), project('shop'), project('web')]);
    inWorkflow.set([]);
    issues.set(undefined);
    menu.openBelow.mockReset();
    TestBed.configureTestingModule({
      providers: [
        { provide: FactoryStore, useValue: { inWorkflow } },
        { provide: NewTasks, useValue: { projects } },
        { provide: IssueProjects, useValue: { chosen: issues } },
        { provide: ContextMenuStore, useValue: menu },
        { provide: ProjectChecksStore, useValue: { commandOf: () => '', load: async () => '' } },
        { provide: ProjectRunStore, useValue: {} },
        { provide: TasksStore, useValue: {} },
      ],
    });
    fixture = TestBed.createComponent(ProjectChecks);
  });

  function names(): string[] {
    fixture.detectChanges();
    const host = fixture.nativeElement as HTMLElement;
    return [...host.querySelectorAll('label')].map((label) =>
      label.firstChild!.textContent!.trim(),
    );
  }
  const others = () => (fixture.nativeElement as HTMLElement).querySelector<HTMLElement>('.others');

  it('shows each project with a task in the workflow once, and that of the issues', () => {
    inWorkflow.set(['web', 'api', 'web'].map((projectId) => ({ task: { projectId } })));
    expect(names()).toEqual(['api', 'web']);
    issues.set(project('shop'));
    expect(names()).toEqual(['api', 'shop', 'web']);
    expect(others()).toBeNull();
  });

  it('shows the only project there is, before any task', () => {
    projects.set([project('api')]);
    expect(names()).toEqual(['api']);
    expect(others()).toBeNull();
  });

  it('adds another project, for the tasks to come', () => {
    inWorkflow.set([{ task: { projectId: 'web' } }]);
    expect(names()).toEqual(['web']);
    others()!.click();
    const items = menu.openBelow.mock.calls[0][1] as MenuItem[];
    expect(items.map(({ label }) => label)).toEqual(['api', 'shop']);
    items[1].run!();
    expect(names()).toEqual(['shop', 'web']);
  });
});

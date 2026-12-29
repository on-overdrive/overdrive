import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Project } from '@backend/domain';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { FactoryStore } from '../factory-store';
import { NewTaskButton } from './new-task-button';

const project = (id: string) => ({ id, name: id }) as Project;

describe('NewTaskButton', () => {
  const visible = signal<Project[]>([]);
  const projectFilter = signal('');
  const openNewTask = vi.fn();
  const openBelow = vi.fn();
  const wanted = vi.fn();

  beforeEach(() => {
    vi.clearAllMocks();
    projectFilter.set('');
    TestBed.configureTestingModule({
      providers: [
        { provide: ProjectsStore, useValue: { visible } },
        {
          provide: FactoryStore,
          useValue: { projectFilter, workflow: signal(undefined), workflows: signal([]) },
        },
        { provide: SelectionStore, useValue: { openNewTask } },
        { provide: ContextMenuStore, useValue: { openBelow } },
      ],
    });
  });

  function press(): void {
    const fixture = TestBed.createComponent(NewTaskButton);
    fixture.componentInstance.projectWanted.subscribe(wanted);
    fixture.detectChanges();
    fixture.nativeElement.querySelector('button').click();
  }

  it('asks for a project first', () => {
    visible.set([]);
    press();
    expect(wanted).toHaveBeenCalled();
  });

  it('goes straight to the only project, or to the one shown', () => {
    visible.set([project('one')]);
    press();
    visible.set([project('one'), project('two')]);
    projectFilter.set('two');
    press();
    expect(openNewTask.mock.calls).toEqual([
      ['one', undefined, undefined],
      ['two', undefined, undefined],
    ]);
  });

  it('lets the user choose among several projects', () => {
    visible.set([project('one'), project('two')]);
    press();
    const [, items] = openBelow.mock.calls[0];
    items[1].run();
    expect(openNewTask).toHaveBeenCalledWith('two', undefined, undefined);
  });
});

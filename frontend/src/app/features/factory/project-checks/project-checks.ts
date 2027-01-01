import { Component, computed, inject, signal } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ChecksCommand } from '../checks-command/checks-command';
import { FactoryStore } from '../factory-store';
import { IssueProjects } from '../issue-projects';
import { NewTasks } from '../new-tasks';

/**
 * The commands the stages of the workflow on screen check with. Each belongs
 * to a project, and a workflow holds tasks of several: those it has now show,
 * and the user can add the others.
 */
@Component({
  selector: 'app-project-checks',
  imports: [ChecksCommand, TranslatePipe],
  templateUrl: './project-checks.html',
  styleUrl: './project-checks.css',
})
export class ProjectChecks {
  private readonly factory = inject(FactoryStore);
  private readonly newTasks = inject(NewTasks);
  private readonly issueProjects = inject(IssueProjects);
  private readonly contextMenu = inject(ContextMenuStore);

  /** The projects the user asked for, which have no task here yet. */
  private readonly added = signal<ReadonlySet<string>>(new Set());
  private readonly concerned = computed(() => {
    const projectIds = new Set(this.factory.inWorkflow().map(({ task }) => task.projectId));
    return new Set([...projectIds, this.issueProjects.chosen()?.id, ...this.added()]);
  });
  protected readonly shown = computed(() => {
    const projects = this.newTasks.projects();
    return projects.length === 1 ? projects : projects.filter(({ id }) => this.concerned().has(id));
  });
  protected readonly others = computed(() =>
    this.newTasks.projects().filter((project) => !this.shown().includes(project)),
  );

  protected chooseAnother(event: MouseEvent): void {
    this.contextMenu.openBelow(
      event,
      this.others().map(({ id, name }) => ({
        label: name,
        run: () => this.added.update((added) => new Set([...added, id])),
      })),
      { searchPlaceholder: 'Search a project' },
    );
  }
}

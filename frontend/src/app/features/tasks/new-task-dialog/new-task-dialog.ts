import { Component, computed, inject, linkedSignal, signal, viewChild } from '@angular/core';
import { IssueTrackersStore, type TrackerIssue } from '@core/integrations/issue-trackers-store';
import { ToastStore } from '@core/notifications/toast-store';
import { matchesShortcut } from '@core/shortcuts/shortcut-format';
import { AgentsStore } from '@core/workspace/agents-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { AUTOMATIC_PROJECT, SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { KeyboardHint } from '@shared/keyboard-hint/keyboard-hint';
import { IssueField } from '../issue-field/issue-field';
import { branchPrefixOf, issueReferenceOf, replaceIssueLink } from '../branch-naming';
import { NewTaskBranchField } from '../new-task-branch-field/new-task-branch-field';
import { NewTaskChoices } from '../new-task-choices/new-task-choices';
import { NewTaskNotes } from '../new-task-notes/new-task-notes';
import { IssueAssignment } from '../issue-assignment';
import { issueDescription } from '../issue-description';
import { defaultBranch, offeredProfile, offeredProvider } from '../new-task-defaults';
import { NewTaskProjectField } from '../new-task-project-field/new-task-project-field';
import { ProjectChooser } from '../project-chooser';
import { rememberNewTask } from '../new-task-preferences';
import { Autofocus } from '@shared/autofocus';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * Creates a task: what the agent should do, an optional tracker issue and the
 * branch of its worktree. The agent and the context profile, which rarely
 * change, sit in the footer.
 */
@Component({
  selector: 'app-new-task-dialog',
  imports: [
    TranslatePipe,
    DialogFrame,
    KeyboardHint,
    Autofocus,
    IssueField,
    NewTaskBranchField,
    NewTaskChoices,
    NewTaskNotes,
    NewTaskProjectField,
  ],
  templateUrl: './new-task-dialog.html',
  styleUrl: './new-task-dialog.css',
  host: { '(keydown)': 'submitOnShortcut($event)' },
})
export class NewTaskDialog {
  private readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);
  private readonly toasts = inject(ToastStore);
  private readonly agents = inject(AgentsStore);
  private readonly panels = inject(PanelsStore);
  private readonly profiles = inject(ContextProfilesStore);
  private readonly projects = inject(ProjectsStore);
  private readonly trackers = inject(IssueTrackersStore);
  private readonly chooser = inject(ProjectChooser);
  private readonly assignment = inject(IssueAssignment);

  /** The project chosen, or AUTOMATIC_PROJECT; empty once the dialog closes. */
  protected readonly projectId = linkedSignal(() => this.selection.projectIdForNewTask() ?? '');
  protected readonly project = computed(() => this.projects.find(this.projectId()));
  /** Whether the agent chooses the project. */
  protected readonly automatic = computed(() => this.projectId() === AUTOMATIC_PROJECT);
  /** Whether the user can change the project: opened from one, the task is for it. */
  protected readonly projectOffered = computed(
    () => this.selection.projectIdForNewTask() === AUTOMATIC_PROJECT,
  );
  protected readonly title = signal('');
  /** The title last taken from the tracker issue, replaced when the issue changes. */
  private offeredTitle = '';
  protected readonly issueKey = signal('');
  protected readonly issueLink = signal('');
  /** The issue read from its tracker, when one is connected. */
  protected readonly trackerIssue = signal<TrackerIssue | undefined>(undefined);
  private readonly issueField = viewChild(IssueField);
  protected readonly providerIdentifier = signal(
    offeredProvider(this.agents, this.selection.agentForNewTask()?.providerIdentifier),
  );
  protected readonly profileIdentifier = signal(offeredProfile(this.profiles));
  protected readonly notes = signal('');
  protected readonly submitting = signal(false);

  private readonly branchField = viewChild(NewTaskBranchField);
  /** The title the task gets: the issue key first, when there is one. */
  protected readonly taskTitle = computed(() =>
    [this.issueKey(), this.title().trim()].filter(Boolean).join(' '),
  );
  protected readonly canSubmit = computed(
    () =>
      this.taskTitle() !== '' &&
      this.providerIdentifier() !== '' &&
      (this.automatic() || !!this.branchField()?.complete()) &&
      !this.submitting(),
  );

  /** An issue link pasted in the title goes to the issue field. */
  protected changeTitle(field: HTMLInputElement): void {
    const { title, link } = replaceIssueLink(field.value);
    const reference = link ? issueReferenceOf(title) : undefined;
    if (link && reference) {
      this.issueField()?.fill(reference.key, link);
      field.value = reference.summary;
      this.title.set(reference.summary);
      return;
    }
    this.title.set(field.value);
  }

  /** The summary of the issue names the task, unless the user wrote a title. */
  protected offerTitle(summary: string): void {
    if (this.title().trim() === '' || this.title() === this.offeredTitle) {
      this.title.set(summary);
      this.offeredTitle = summary;
    }
  }

  protected submitOnShortcut(event: KeyboardEvent): void {
    if (matchesShortcut(event, 'Mod+Enter')) {
      event.preventDefault();
      void this.submit();
    }
  }

  protected close(): void {
    this.selection.closeNewTask();
  }

  protected async submit(): Promise<void> {
    const projectId = this.projectId();
    if (!projectId || !this.canSubmit()) {
      return;
    }
    this.submitting.set(true);
    // The model and the mode of an agent mean nothing to another the user chose instead.
    const offered = this.selection.agentForNewTask();
    const agent = offered?.providerIdentifier === this.providerIdentifier() ? offered : undefined;
    try {
      // The dialog may be closed while the tracker or the user answers.
      const issue = await this.issueField()?.settled();
      if (!(await this.assignment.mayStart(issue)) || this.projectId() !== projectId) {
        return;
      }
      const project = this.project() ?? (await this.chooser.choose(this.work()));
      const branch =
        this.branchField()?.choice(project) ?? (await defaultBranch(project, this.taskTitle()));
      if (this.projectId() !== projectId) {
        return;
      }
      await this.tasks.create({
        projectId: project.id,
        title: this.taskTitle(),
        providerIdentifier: this.providerIdentifier(),
        contextProfileIdentifier: this.profileIdentifier(),
        startPoint: branch.startPoint,
        branchName: branch.branchName,
        notes: this.notes(),
        issueDescription: issueDescription({
          key: this.issueKey(),
          link: this.issueLink(),
          issue: this.trackerIssue(),
          trackerConnected: this.trackers.connected(),
        }),
        pinnedFiles: [],
        withoutAgent: false,
        prompt: this.firstInstruction(),
        model: agent?.model,
        effort: agent?.effort,
        mode: agent?.mode,
        factoryStage: this.selection.factoryPlaceForNewTask(),
      });
      if (!agent) {
        this.agents.rememberDefault(this.providerIdentifier());
      }
      if (branch.branchName) {
        rememberNewTask(project.id, branch.startedFrom, branchPrefixOf(branch.branchName));
      }
      this.close();
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.submitting.set(false);
    }
  }

  /** What tells the agent which project the task is for. */
  private work(): string {
    return [this.taskTitle(), this.notes(), this.trackerIssue()?.brief]
      .filter(Boolean)
      .join('\n\n');
  }

  /**
   * From the factory, the agent starts at once on what the user wrote, as its
   * terminal is not on screen; elsewhere it waits for them there.
   */
  private firstInstruction(): string {
    const agent = this.agents
      .usable()
      .find((provider) => provider.identifier === this.providerIdentifier());
    return this.panels.factoryOpen() && agent?.supportsPrompt ? this.taskTitle() : '';
  }
}

import { Component, computed, inject, signal, viewChild } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { IssueTrackersStore, type TrackerIssue } from '@core/integrations/issue-trackers-store';
import { ToastStore } from '@core/notifications/toast-store';
import { matchesShortcut } from '@core/shortcuts/shortcut-format';
import { AgentsStore } from '@core/workspace/agents-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { KeyboardHint } from '@shared/keyboard-hint/keyboard-hint';
import { IssueField, takenBy } from '../issue-field/issue-field';
import { branchPrefixOf, issueReferenceOf, replaceIssueLink } from '../branch-naming';
import { NewTaskBranchField } from '../new-task-branch-field/new-task-branch-field';
import { NewTaskChoices } from '../new-task-choices/new-task-choices';
import { NewTaskNotes } from '../new-task-notes/new-task-notes';
import { issueDescription } from '../issue-description';
import { rememberNewTask } from '../new-task-preferences';
import { Autofocus } from '@shared/autofocus';
import { I18nStore } from '@shared/i18n/i18n-store';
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
  private readonly confirmations = inject(ConfirmationStore);
  private readonly i18n = inject(I18nStore);

  protected readonly project = computed(() =>
    this.projects.find(this.selection.projectIdForNewTask() ?? ''),
  );
  protected readonly offeredTracker = this.selection.trackerForNewTask;
  protected readonly title = signal('');
  /** The title last taken from the tracker issue, replaced when the issue changes. */
  private offeredTitle = '';
  protected readonly issueKey = signal('');
  protected readonly issueLink = signal('');
  /** The issue read from its tracker, when one is connected. */
  protected readonly trackerIssue = signal<TrackerIssue | undefined>(undefined);
  private readonly issueField = viewChild(IssueField);
  protected readonly providerIdentifier = signal(this.offeredProvider());
  /** The default profile, unless it disappeared since it was chosen. */
  protected readonly profileIdentifier = signal(
    this.profiles
      .profiles()
      .some((profile) => profile.identifier === this.profiles.defaultIdentifier())
      ? this.profiles.defaultIdentifier()
      : '',
  );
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
      !!this.branchField()?.complete() &&
      !this.submitting(),
  );

  /** The agent the task is offered, such as that of its stage in the factory, when it can start. */
  private offeredProvider(): string {
    const offered = this.selection.agentForNewTask()?.providerIdentifier;
    return this.agents.usable().some((provider) => provider.identifier === offered)
      ? offered!
      : this.agents.defaultProvider();
  }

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
    const project = this.project();
    const branchField = this.branchField();
    if (!project || !branchField || !this.canSubmit()) {
      return;
    }
    this.submitting.set(true);
    // The model and the mode of an agent mean nothing to another the user chose instead.
    const offered = this.selection.agentForNewTask();
    const agent = offered?.providerIdentifier === this.providerIdentifier() ? offered : undefined;
    try {
      // The dialog may be closed while the tracker or the user answers.
      if (!(await this.issueIsFree()) || this.project() !== project) {
        return;
      }
      const branch = branchField.choice();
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

  /** Asks before starting on an issue that someone else is assigned to. */
  private async issueIsFree(): Promise<boolean> {
    const issue = await this.issueField()?.settled();
    const assignee = takenBy(issue);
    if (!issue || !assignee) {
      return true;
    }
    return this.confirmations.ask({
      title: this.i18n.t('{key} is assigned to {name}', { key: issue.key, name: assignee }),
      message: this.i18n.t('They may be working on it already. Create the task anyway?'),
      confirmLabel: 'Create anyway',
      tone: 'primary',
    });
  }
}

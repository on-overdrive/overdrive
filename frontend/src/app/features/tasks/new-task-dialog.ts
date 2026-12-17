import { Component, computed, inject, signal, viewChild } from '@angular/core';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { IssueTrackersStore, type TrackerIssue } from '@core/integrations/issue-trackers-store';
import { ToastStore } from '@core/notifications/toast-store';
import { matchesShortcut } from '@core/shortcuts/shortcut-format';
import { AgentsStore } from '@core/workspace/agents-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { AgentIcon } from '@shared/agent-icon';
import { DialogFrame } from '@shared/dialog-frame';
import { Icon } from '@shared/icon';
import { KeyboardHint } from '@shared/keyboard-hint';
import { IssueField, takenBy } from './issue-field';
import { branchPrefixOf, issueReferenceOf, replaceIssueLink } from './branch-naming';
import { NewTaskBranchField } from './new-task-branch-field';
import { rememberNewTask } from './new-task-preferences';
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
    AgentIcon,
    Icon,
    KeyboardHint,
    Autofocus,
    IssueField,
    NewTaskBranchField,
  ],
  templateUrl: './new-task-dialog.html',
  styleUrl: './new-task-dialog.css',
  host: { '(keydown)': 'submitOnShortcut($event)' },
})
export class NewTaskDialog {
  private readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);
  private readonly toasts = inject(ToastStore);
  private readonly contextMenu = inject(ContextMenuStore);
  protected readonly agents = inject(AgentsStore);
  protected readonly profiles = inject(ContextProfilesStore);
  private readonly projects = inject(ProjectsStore);
  private readonly trackers = inject(IssueTrackersStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly i18n = inject(I18nStore);

  protected readonly project = computed(() =>
    this.projects.find(this.selection.projectIdForNewTask() ?? ''),
  );
  protected readonly title = signal('');
  /** The title last taken from the tracker issue, replaced when the issue changes. */
  private offeredTitle = '';
  protected readonly issueKey = signal('');
  protected readonly issueLink = signal('');
  /** The issue read from its tracker, when one is connected. */
  protected readonly trackerIssue = signal<TrackerIssue | undefined>(undefined);
  private readonly issueField = viewChild(IssueField);
  protected readonly providerIdentifier = signal(this.agents.defaultProvider());
  /** The default profile, unless it disappeared since it was chosen. */
  protected readonly profileIdentifier = signal(
    this.profiles
      .profiles()
      .some((profile) => profile.identifier === this.profiles.defaultIdentifier())
      ? this.profiles.defaultIdentifier()
      : '',
  );
  protected readonly notes = signal('');
  protected readonly showNotes = signal(false);
  protected readonly submitting = signal(false);

  private readonly branchField = viewChild(NewTaskBranchField);
  /** The title the task gets: the issue key first, when there is one. */
  protected readonly taskTitle = computed(() =>
    [this.issueKey(), this.title().trim()].filter(Boolean).join(' '),
  );
  protected readonly profileName = computed(
    () =>
      this.profiles.profiles().find((profile) => profile.identifier === this.profileIdentifier())
        ?.name ?? 'No profile',
  );

  protected readonly canSubmit = computed(
    () =>
      this.taskTitle() !== '' &&
      this.providerIdentifier() !== '' &&
      !!this.branchField()?.complete() &&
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

  protected chooseAgent(event: MouseEvent): void {
    this.contextMenu.openBelow(
      event,
      this.agents.providers().map((provider) => ({
        label: provider.displayName,
        icon: provider.identifier === this.providerIdentifier() ? 'check' : undefined,
        hint: provider.installed ? undefined : 'not installed',
        disabled: !provider.installed,
        run: () => this.providerIdentifier.set(provider.identifier),
      })),
    );
  }

  protected chooseProfile(event: MouseEvent): void {
    const choose = (identifier: string) => () => this.profileIdentifier.set(identifier);
    this.contextMenu.openBelow(event, [
      {
        label: 'No profile',
        icon: this.profileIdentifier() === '' ? 'check' : undefined,
        run: choose(''),
      },
      ...this.profiles.profiles().map((profile) => ({
        label: profile.name,
        icon: profile.identifier === this.profileIdentifier() ? ('check' as const) : undefined,
        run: choose(profile.identifier),
      })),
    ]);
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
        issueDescription: this.issueReference(),
        pinnedFiles: [],
        withoutAgent: false,
        prompt: '',
      });
      this.agents.rememberDefault(this.providerIdentifier());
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

  /**
   * The agent learns which tracker issue the task is about, and what it says;
   * without a connected tracker, at least its key and link.
   */
  private issueReference(): string {
    const key = this.issueKey();
    if (!key) {
      return '';
    }
    const brief = this.trackerIssue()?.brief;
    if (brief) {
      return brief;
    }
    // A brief still on its way is read by the backend, from the key in the
    // title, while it prepares the worktree.
    if (this.trackers.connected()) {
      return '';
    }
    const link = this.issueLink();
    return `Issue ${key}${link ? ': ' + link : ''}`;
  }
}

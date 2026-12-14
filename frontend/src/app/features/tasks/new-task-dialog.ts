import { Component, computed, effect, inject, signal, viewChild } from '@angular/core';
import { Service as WorktreesService, type Branch } from '@backend/features/worktrees';
import type { StartPoint } from '@backend/features/tasks';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { IssueTrackersStore, type TrackerIssue } from '@core/integrations/issue-trackers-store';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { matchesShortcut } from '@core/shortcuts/shortcut-format';
import { AgentsStore } from '@core/workspace/agents-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { AgentIcon } from '@shared/agent-icon';
import { Combobox, type ComboboxOption } from '@shared/combobox';
import { DialogFrame } from '@shared/dialog-frame';
import { Icon } from '@shared/icon';
import { KeyboardHint } from '@shared/keyboard-hint';
import { IssueField, takenBy } from './issue-field';
import { branchNameFor, branchPrefixOf, issueReferenceOf, replaceIssueLink } from './branch-naming';
import {
  rememberNewTask,
  rememberedBranchPrefix,
  rememberedStartPoint,
} from './new-task-preferences';
import { Autofocus } from '@shared/autofocus';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Branches a new task usually starts from, in order of preference. */
const USUAL_START_POINTS = ['develop', 'origin/develop'];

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
    Combobox,
    AgentIcon,
    Icon,
    KeyboardHint,
    Autofocus,
    IssueField,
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

  private readonly branches = signal<Branch[]>([]);
  protected readonly useExistingBranch = signal(false);
  protected readonly existingBranch = signal('');
  /** The branch name typed by the user; until then it follows the title. */
  private readonly editedBranchName = signal<string | undefined>(undefined);
  protected readonly chosenStartPoint = signal<string | undefined>(undefined);

  protected readonly branchPrefix = computed(() =>
    rememberedBranchPrefix(this.project()?.id ?? ''),
  );
  /** The title the task gets: the issue key first, when there is one. */
  private readonly taskTitle = computed(() =>
    [this.issueKey(), this.title().trim()].filter(Boolean).join(' '),
  );
  protected readonly branchName = computed(
    () => this.editedBranchName() ?? branchNameFor(this.taskTitle(), this.branchPrefix()),
  );

  /** The last start point of the project, else develop, else the base branch. */
  private readonly defaultStartPoint = computed(() => {
    const project = this.project();
    if (!project) {
      return '';
    }
    const names = new Set(this.branches().map((branch) => branch.name));
    const remembered = rememberedStartPoint(project.id);
    if (remembered && (names.size === 0 || names.has(remembered))) {
      return remembered;
    }
    return USUAL_START_POINTS.find((name) => names.has(name)) ?? project.baseBranch;
  });
  protected readonly startPoint = computed(
    () => this.chosenStartPoint() ?? this.defaultStartPoint(),
  );

  protected readonly startPoints = computed<ComboboxOption[]>(() =>
    this.branches().map((branch) => ({
      value: branch.name,
      detail: branch.remote ? 'remote' : undefined,
    })),
  );
  protected readonly localBranches = computed<ComboboxOption[]>(() =>
    this.branches()
      .filter((branch) => !branch.remote)
      .map((branch) => ({ value: branch.name })),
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
      (this.useExistingBranch()
        ? this.existingBranch().trim() !== ''
        : this.startPoint().trim() !== '') &&
      !this.submitting(),
  );

  constructor() {
    effect(() => {
      const path = this.project()?.path;
      if (inDesktopHost() && path) {
        void WorktreesService.Branches(path).then((branches) => this.branches.set(branches ?? []));
      }
    });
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

  protected editBranchName(name: string): void {
    this.editedBranchName.set(name.trim() === '' ? undefined : name);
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
    if (!project || !this.canSubmit()) {
      return;
    }
    this.submitting.set(true);
    try {
      // The dialog may be closed while the tracker or the user answers.
      if (!(await this.issueIsFree()) || this.project() !== project) {
        return;
      }
      const existing = this.useExistingBranch();
      const startPoint = this.startPoint().trim();
      const branchName = existing ? '' : this.branchName().trim();
      await this.tasks.create({
        projectId: project.id,
        title: this.taskTitle(),
        providerIdentifier: this.providerIdentifier(),
        contextProfileIdentifier: this.profileIdentifier(),
        startPoint: this.startPointRequest(startPoint, project.baseBranch),
        branchName,
        notes: this.notes(),
        issueDescription: this.issueReference(),
        pinnedFiles: [],
        withoutAgent: false,
        prompt: '',
      });
      this.agents.rememberDefault(this.providerIdentifier());
      if (!existing) {
        rememberNewTask(project.id, startPoint, branchPrefixOf(branchName));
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

  private startPointRequest(startPoint: string, baseBranch: string): StartPoint {
    if (this.useExistingBranch()) {
      return { kind: 'existingBranch', value: this.existingBranch().trim() };
    }
    // The base branch falls back to its remote when it has no local copy.
    return startPoint === baseBranch
      ? { kind: 'base', value: '' }
      : { kind: 'revision', value: startPoint };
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

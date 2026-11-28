import { Component, computed, effect, inject, signal } from '@angular/core';
import type { Issue, IssueSummary } from '@backend/features/jira';
import { Service as WorktreesService, type Branch } from '@backend/features/worktrees';
import type { StartPoint } from '@backend/features/tasks';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { JiraStore } from '@core/integrations/jira-store';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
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
import { JiraIssuePicker } from './jira-issue-picker';
import { branchNameFor, branchPrefixOf, issueReferenceOf, replaceIssueLink } from './branch-naming';
import {
  rememberNewTask,
  rememberedBranchPrefix,
  rememberedStartPoint,
} from './new-task-preferences';
import { Autofocus } from '@shared/autofocus';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Branches a new task usually starts from, in order of preference. */
const USUAL_START_POINTS = ['develop', 'origin/develop'];

/** Pause after the last key stroke before the issue is looked up in Jira. */
const ISSUE_LOOKUP_DELAY_MILLISECONDS = 400;

/**
 * Creates a task: what the agent should do and the branch of its worktree.
 * The agent and the context profile, which rarely change, sit in the footer.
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
    JiraIssuePicker,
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
  protected readonly jira = inject(JiraStore);

  protected readonly project = computed(() =>
    this.projects.find(this.selection.projectIdForNewTask() ?? ''),
  );
  protected readonly title = signal('');
  protected readonly issueLink = signal('');
  protected readonly issue = computed(() => issueReferenceOf(this.title()));
  private readonly issueKey = computed(() => this.issue()?.key ?? '');
  /** The issue read from Jira, when it is connected. */
  protected readonly jiraIssue = signal<Issue | undefined>(undefined);
  protected readonly jiraFailure = signal('');
  protected readonly providerIdentifier = signal(this.agents.defaultProvider());
  /** The default profile, unless it disappeared since it was chosen. */
  protected readonly profileIdentifier = signal(
    this.profiles
      .profiles()
      .some((profile) => profile.identifier === this.profiles.defaultIdentifier())
      ? this.profiles.defaultIdentifier()
      : '',
  );
  protected readonly issueDescription = signal('');
  protected readonly notes = signal('');
  protected readonly showContext = signal(false);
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
  protected readonly branchName = computed(
    () => this.editedBranchName() ?? branchNameFor(this.title(), this.branchPrefix()),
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
      this.title().trim() !== '' &&
      this.providerIdentifier() !== '' &&
      (this.useExistingBranch()
        ? this.existingBranch().trim() !== ''
        : this.startPoint().trim() !== '') &&
      !this.submitting(),
  );

  constructor() {
    effect((onCleanup) => {
      const key = this.issueKey();
      this.jiraIssue.set(undefined);
      this.jiraFailure.set('');
      if (key && this.jira.connected()) {
        const timer = setTimeout(() => void this.lookUp(key), ISSUE_LOOKUP_DELAY_MILLISECONDS);
        onCleanup(() => clearTimeout(timer));
      }
    });
    effect(() => {
      const path = this.project()?.path;
      if (inDesktopHost() && path) {
        void WorktreesService.Branches(path).then((branches) => this.branches.set(branches ?? []));
      }
    });
  }

  /** A pasted Jira link becomes the issue key at the start of the title. */
  protected changeTitle(field: HTMLInputElement): void {
    const { title, link } = replaceIssueLink(field.value);
    if (link) {
      this.issueLink.set(link);
      field.value = title;
    }
    this.title.set(title);
  }

  /** A picked issue names the task; its details load as for a typed key. */
  protected pickIssue(issue: IssueSummary): void {
    this.title.set(`${issue.key} ${issue.summary}`);
  }

  /** Reads the issue; a title made of its key alone gets its summary. */
  private async lookUp(key: string): Promise<void> {
    try {
      const issue = await this.jira.issue(key);
      if (this.issueKey() !== key) {
        return;
      }
      this.jiraIssue.set(issue);
      if (this.issue()?.summary.trim() === '') {
        this.title.set(`${key} ${issue.summary}`);
      }
    } catch (error) {
      if (this.issueKey() === key) {
        this.jiraFailure.set(readFailure(error).message);
      }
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
    const existing = this.useExistingBranch();
    const startPoint = this.startPoint().trim();
    const branchName = existing ? '' : this.branchName().trim();
    this.submitting.set(true);
    try {
      await this.tasks.create({
        projectId: project.id,
        title: this.title().trim(),
        providerIdentifier: this.providerIdentifier(),
        contextProfileIdentifier: this.profileIdentifier(),
        startPoint: this.startPointRequest(startPoint, project.baseBranch),
        branchName,
        notes: this.notes(),
        issueDescription: this.issueDescriptionWithReference(),
        pinnedFiles: [],
        withoutAgent: false,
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

  private startPointRequest(startPoint: string, baseBranch: string): StartPoint {
    if (this.useExistingBranch()) {
      return { kind: 'existingBranch', value: this.existingBranch().trim() };
    }
    // The base branch falls back to its remote when it has no local copy.
    return startPoint === baseBranch
      ? { kind: 'base', value: '' }
      : { kind: 'revision', value: startPoint };
  }

  /** The agent learns which Jira issue the task is about, and what it says. */
  private issueDescriptionWithReference(): string {
    const issue = this.issue();
    if (!issue) {
      return this.issueDescription();
    }
    const fromJira = this.jiraIssue();
    const link = this.issueLink();
    // The brief from Jira says it all; a key alone gets at least its link.
    const reference = fromJira?.brief ?? `Jira issue ${issue.key}${link ? ': ' + link : ''}`;
    return [reference, this.issueDescription()].filter((part) => part.trim() !== '').join('\n\n');
  }
}

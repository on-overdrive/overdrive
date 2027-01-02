import {
  Component,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
} from '@angular/core';
import type { Task } from '@backend/domain';
import { Service as SourceControlService } from '@backend/features/sourcecontrol';
import { Service as WorktreesService } from '@backend/features/worktrees';
import { WithoutHooks } from '@core/dialogs/without-hooks';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { matchesShortcut } from '@core/shortcuts/shortcut-format';
import { ProjectsStore } from '@core/workspace/projects-store';
import { Autofocus } from '@shared/autofocus';
import { Combobox, type ComboboxOption } from '@shared/combobox/combobox';
import { baseBranchOf } from '../base-branch';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { I18nStore } from '@shared/i18n/i18n-store';
import { openExternalUrl } from '@core/runtime/external-link';
import { ShortcutPopupTrigger } from '@shared/shortcut-popup-trigger';

/** Opens a pull request for the branch of a task, pushing it first if needed. */
@Component({
  selector: 'app-pull-request-form',
  imports: [TranslatePipe, Autofocus, Combobox, ShortcutPopupTrigger],
  host: { '(keydown)': 'submitOnShortcut($event)' },
  templateUrl: './pull-request-form.html',
  styleUrl: './pull-request-form.css',
})
export class PullRequestForm {
  readonly task = input.required<Task>();
  readonly opened = output<void>();
  readonly cancelled = output<void>();

  private readonly reviews = inject(ReviewsStore);
  private readonly projects = inject(ProjectsStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  private readonly withoutHooks = inject(WithoutHooks);
  protected readonly title = signal('');
  protected readonly body = signal('');
  protected readonly baseBranch = signal('');
  protected readonly draft = signal(false);
  protected readonly submitting = signal(false);
  protected readonly failure = signal('');
  private readonly remoteBranches = signal<string[]>([]);

  protected readonly baseBranches = computed<ComboboxOption[]>(() =>
    this.remoteBranches()
      .filter((name) => name !== this.task().branch)
      .map((value) => ({ value })),
  );
  protected readonly canSubmit = computed(
    () => this.title().trim() !== '' && this.baseBranch().trim() !== '' && !this.submitting(),
  );

  constructor() {
    // Filled once per task: a status change of the task keeps what is typed.
    const taskId = computed(() => this.task().id);
    effect(() => {
      taskId();
      untracked(() => this.fill(this.task()));
    });
  }

  private fill(task: Task): void {
    const project = this.projects.find(task.projectId);
    this.title.set(task.title);
    this.baseBranch.set(baseBranchOf(task.startPoint, project?.baseBranch ?? ''));
    if (inDesktopHost()) {
      void WorktreesService.Branches(task.worktreePath).then((branches) => {
        const names = (branches ?? [])
          .filter((branch) => branch.remote)
          .map((branch) => baseBranchOf(branch.name, ''))
          .filter((name) => name !== '');
        this.remoteBranches.set([...new Set(names)]);
      });
    }
  }

  protected submitOnShortcut(event: KeyboardEvent): void {
    if (matchesShortcut(event, 'Mod+Enter')) {
      event.preventDefault();
      void this.submit();
    }
  }

  protected async submit(): Promise<void> {
    if (!this.canSubmit()) {
      return;
    }
    const task = this.task();
    this.submitting.set(true);
    this.failure.set('');
    try {
      // The forge only knows pushed commits.
      const status = await SourceControlService.Status(task.worktreePath);
      if (!status.upstream || status.ahead > 0) {
        await this.withoutHooks.offer(
          'push',
          () => SourceControlService.Push(task.worktreePath),
          () => SourceControlService.PushWithoutHooks(task.worktreePath),
        );
      }
      const pullRequest = await this.reviews.openPullRequest(task, {
        worktreePath: task.worktreePath,
        branch: task.branch,
        baseBranch: this.baseBranch().trim(),
        title: this.title().trim(),
        body: this.body(),
        draft: this.draft(),
      });
      this.toasts.show(
        this.i18n.t('Opened pull request #{number}', { number: pullRequest.number }),
        'success',
        {
          label: 'View',
          run: () => void openExternalUrl(pullRequest.url),
        },
      );
      this.opened.emit();
    } catch (error) {
      this.failure.set(readFailure(error).message);
    } finally {
      this.submitting.set(false);
    }
  }
}

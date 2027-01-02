import { Component, computed, inject, input } from '@angular/core';
import { Clipboard } from '@wailsio/runtime';
import type { PullRequest } from '@backend/features/reviews';
import { Owner } from '@backend/features/workflows';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { openExternalUrl } from '@core/runtime/external-link';
import { AgentsStore } from '@core/workspace/agents-store';
import { OpenFolderMenu } from '@core/workspace/open-folder-menu';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { Icon } from '@shared/icon/icon';
import { pullRequestLook } from '@shared/review-states';
import type { FactoryTask } from '../factory-task';

/** Who has a task, and where its work is. */
@Component({
  selector: 'app-task-facts',
  imports: [Icon, IconButton, TranslatePipe],
  templateUrl: './task-facts.html',
  styleUrl: './task-facts.css',
})
export class TaskFacts {
  private readonly agents = inject(AgentsStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly openFolderMenu = inject(OpenFolderMenu);
  private readonly projects = inject(ProjectsStore);
  private readonly toasts = inject(ToastStore);

  readonly entry = input.required<FactoryTask>();
  readonly pullRequest = input<PullRequest>();

  protected readonly forUser = computed(() => this.entry().owner === Owner.OwnerHuman);
  protected readonly project = computed(
    () => this.projects.find(this.entry().task.projectId)?.name ?? '',
  );
  protected readonly agent = computed(() =>
    this.agents.displayName(this.entry().task.providerIdentifier),
  );
  protected readonly look = computed(() => {
    const pullRequest = this.pullRequest();
    return pullRequest && pullRequestLook(pullRequest);
  });
  /** The path of the worktree, its last folder apart: it is the one to read. */
  protected readonly path = computed(() => {
    const whole = this.entry().task.worktreePath;
    const [folder = ''] = /[^/\\]*[/\\]?$/.exec(whole) ?? [];
    return whole ? { whole, parents: whole.slice(0, whole.length - folder.length), folder } : null;
  });

  protected async copy(path: string): Promise<void> {
    try {
      await Clipboard.SetText(path);
      this.toasts.show('Copied', 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected openFolder(event: MouseEvent, path: string): void {
    this.contextMenu.openBelow(event, this.openFolderMenu.itemsFor(path));
  }

  protected openPullRequest(url: string): void {
    void openExternalUrl(url);
  }
}

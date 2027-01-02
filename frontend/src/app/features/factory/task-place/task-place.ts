import { Component, computed, DestroyRef, inject, input, signal } from '@angular/core';
import { Clipboard } from '@wailsio/runtime';
import { Owner } from '@backend/features/workflows';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { OpenFolderMenu } from '@core/workspace/open-folder-menu';
import { ProjectsStore } from '@core/workspace/projects-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { Icon } from '@shared/icon/icon';
import { timeSince } from '@shared/time-since';
import type { FactoryTask } from '../factory-task';

const CLOCK_INTERVAL_MILLISECONDS = 30_000;

/** Where a task is: its project, who has it since when, and the folder of its work. */
@Component({
  selector: 'app-task-place',
  imports: [Icon, IconButton, TranslatePipe],
  templateUrl: './task-place.html',
  styleUrl: './task-place.css',
})
export class TaskPlace {
  private readonly agents = inject(AgentsStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly openFolderMenu = inject(OpenFolderMenu);
  private readonly projects = inject(ProjectsStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  readonly entry = input.required<FactoryTask>();
  /** When the task came to the state it is in; empty when unknown. */
  readonly since = input('');

  private readonly now = signal(Date.now());
  protected readonly line = computed(() => {
    const { task, owner, stage } = this.entry();
    const forUser = owner === Owner.OwnerHuman && !stage.final;
    return [
      this.projects.find(task.projectId)?.name,
      forUser ? this.i18n.t('You') : this.agents.displayName(task.providerIdentifier),
      this.since() && timeSince(this.since(), this.i18n.language(), this.now()),
    ]
      .filter(Boolean)
      .join(' · ');
  });
  protected readonly path = computed(() => this.entry().task.worktreePath);
  /** The last folder of the path, which tells the worktrees apart. */
  protected readonly folder = computed(
    () => this.path().split(/[/\\]/).filter(Boolean).at(-1) ?? '',
  );

  constructor() {
    const clock = setInterval(() => this.now.set(Date.now()), CLOCK_INTERVAL_MILLISECONDS);
    inject(DestroyRef).onDestroy(() => clearInterval(clock));
  }

  protected openFolder(event: MouseEvent): void {
    this.contextMenu.openBelow(event, this.openFolderMenu.itemsFor(this.path()));
  }

  protected async copy(): Promise<void> {
    try {
      await Clipboard.SetText(this.path());
      this.toasts.show('Copied', 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

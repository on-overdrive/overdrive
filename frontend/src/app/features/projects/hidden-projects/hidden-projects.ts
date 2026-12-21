import { Component, computed, inject, signal } from '@angular/core';
import { BotsStore } from '@core/workspace/bots-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The hidden projects, folded at the bottom of the sidebar. */
@Component({
  selector: 'app-hidden-projects',
  imports: [TranslatePipe, Icon, IconButton, ProjectAvatar],
  templateUrl: './hidden-projects.html',
  styleUrl: './hidden-projects.css',
})
export class HiddenProjects {
  protected readonly projects = inject(ProjectsStore);
  private readonly bots = inject(BotsStore);
  /** The projects the user hid; the folders of the bots are theirs, not the user's. */
  protected readonly hidden = computed(() =>
    this.projects.hidden().filter((project) => !this.bots.projectIds().has(project.id)),
  );
  protected readonly open = signal(false);
}

import { Component, input, output } from '@angular/core';
import type { BackgroundShell, Project } from '@backend/domain';
import { BackgroundShellsBadge } from '@shared/background-shells-badge/background-shells-badge';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * The title row of a project card: collapse and a new task; a right click
 * on the card opens its menu.
 * Dragging the row reorders the project.
 */
@Component({
  selector: 'app-project-header',
  imports: [TranslatePipe, Icon, IconButton, ProjectAvatar, BackgroundShellsBadge],
  host: {
    draggable: 'true',
    '(dragstart)': 'dragStarted.emit($event)',
    '(dragend)': 'dragEnded.emit()',
  },
  templateUrl: './project-header.html',
  styleUrl: './project-header.css',
})
export class ProjectHeader {
  readonly project = input.required<Project>();
  readonly expanded = input.required<boolean>();
  /** The background commands of the tasks, shown while they are folded away. */
  readonly shells = input<BackgroundShell[]>([]);
  /** The command that starts a task in this project, if any. */
  readonly newTaskCommand = input('');
  readonly toggled = output<void>();
  readonly unpinned = output<void>();
  readonly avatarRequested = output<void>();
  readonly newTaskRequested = output<void>();
  readonly dragStarted = output<DragEvent>();
  readonly dragEnded = output<void>();
}

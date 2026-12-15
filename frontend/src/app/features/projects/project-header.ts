import { Component, input, output } from '@angular/core';
import type { BackgroundShell, Project } from '@backend/domain';
import { BackgroundShellsBadge } from '@shared/background-shells-badge';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { ProjectAvatar } from '@shared/project-avatar';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * The title row of a project card: collapse and a new task; a right click
 * on the card opens its menu.
 * Dragging the row reorders the project, when the sidebar lists them in the
 * user's order.
 */
@Component({
  selector: 'app-project-header',
  imports: [TranslatePipe, Icon, IconButton, ProjectAvatar, BackgroundShellsBadge],
  host: {
    '[attr.draggable]': 'reorderable()',
    '(dragstart)': 'dragStarted.emit($event)',
    '(dragend)': 'dragEnded.emit()',
  },
  template: `
    <button type="button" class="title" [attr.aria-expanded]="expanded()" (click)="toggled.emit()">
      <app-icon [name]="expanded() ? 'chevronDown' : 'chevronRight'" [size]="12" />
      <app-project-avatar
        class="avatar"
        [name]="project().name"
        [color]="project().avatarColor"
        [letter]="project().avatarLetter"
        [size]="20"
        [title]="'Customize the icon' | t"
        (click)="$event.stopPropagation(); avatarRequested.emit()"
      />
      <span class="name">{{ project().name }}</span>
      @if (!project().gitRepository) {
        <span class="badge" [title]="'Not a git repository: no worktrees' | t">{{
          'no git' | t
        }}</span>
      }
      @if (shells().length > 0) {
        <app-background-shells-badge [shells]="shells()" />
      }
    </button>
    @if (project().pinned) {
      <app-icon-button
        class="pinned"
        icon="pin"
        label="Pinned: click to unpin"
        [size]="14"
        (pressed)="unpinned.emit()"
      />
    }
    <app-icon-button
      class="new-task"
      [attr.data-tour]="project().gitRepository ? 'new-worktree' : null"
      icon="plus"
      label="New task"
      [size]="14"
      (pressed)="newTaskRequested.emit()"
    />
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      padding: var(--space-2);
    }
    .title {
      display: flex;
      flex: 1;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
      height: 28px;
      padding: 0 var(--space-2);
      border: none;
      background: none;
      color: var(--color-text-strong);
      font-weight: 600;
      cursor: pointer;
    }
    .avatar {
      cursor: pointer;
    }
    .avatar:hover {
      filter: brightness(1.1);
    }
    /* The name gives way first: the chips keep their one line. */
    .name {
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .badge {
      flex: none;
      padding: 0 5px;
      border-radius: 999px;
      background: var(--color-active);
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      font-weight: 500;
      line-height: 18px;
      white-space: nowrap;
    }
    .pinned {
      color: var(--color-accent);
    }
  `,
})
export class ProjectHeader {
  readonly project = input.required<Project>();
  readonly expanded = input.required<boolean>();
  /** The background commands of the tasks, shown while they are folded away. */
  readonly shells = input<BackgroundShell[]>([]);
  readonly toggled = output<void>();
  readonly unpinned = output<void>();
  readonly avatarRequested = output<void>();
  readonly newTaskRequested = output<void>();
  /** Whether dragging the row reorders the project. */
  readonly reorderable = input(true);
  readonly dragStarted = output<DragEvent>();
  readonly dragEnded = output<void>();
}

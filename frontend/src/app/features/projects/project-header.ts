import { Component, input, output } from '@angular/core';
import type { Project } from '@backend/domain';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { ProjectAvatar } from '@shared/project-avatar';

/** The title row of a project card: collapse, and its menu. */
@Component({
  selector: 'app-project-header',
  imports: [Icon, IconButton, ProjectAvatar],
  template: `
    <span
      class="grip"
      draggable="true"
      title="Drag to reorder"
      (dragstart)="dragStarted.emit($event)"
      (dragend)="dragEnded.emit()"
    >
      <app-icon name="grip" [size]="14" />
    </span>
    <button type="button" class="title" [attr.aria-expanded]="expanded()" (click)="toggled.emit()">
      <app-icon [name]="expanded() ? 'chevronDown' : 'chevronRight'" [size]="12" />
      <app-project-avatar
        class="avatar"
        [name]="project().name"
        [color]="project().avatarColor"
        [letter]="project().avatarLetter"
        [size]="20"
        title="Customize the icon"
        (click)="$event.stopPropagation(); avatarRequested.emit()"
      />
      <span class="name">{{ project().name }}</span>
      @if (!project().gitRepository) {
        <span class="badge" title="Not a git repository: no worktrees">no git</span>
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
      class="menu"
      icon="settings"
      label="Project actions"
      [size]="14"
      (pressed)="menuRequested.emit($event)"
    />
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      padding: var(--space-2) var(--space-2) var(--space-2) var(--space-1);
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
    .name {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .badge {
      padding: 0 var(--space-3);
      border-radius: 8px;
      background: var(--color-active);
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      font-weight: 500;
    }
    .grip {
      display: inline-flex;
      align-items: center;
      width: 14px;
      color: var(--color-text-subtle);
      cursor: grab;
      opacity: 0;
      transition: opacity var(--duration-fast);
    }
    .menu {
      opacity: 0;
      transition: opacity var(--duration-fast);
    }
    .pinned {
      color: var(--color-accent);
    }
    :host:hover .grip,
    :host:hover .menu,
    :host:focus-within .menu {
      opacity: 1;
    }
  `,
})
export class ProjectHeader {
  readonly project = input.required<Project>();
  readonly expanded = input.required<boolean>();
  readonly toggled = output<void>();
  readonly menuRequested = output<MouseEvent>();
  readonly unpinned = output<void>();
  readonly avatarRequested = output<void>();
  readonly dragStarted = output<DragEvent>();
  readonly dragEnded = output<void>();
}

import { Component, input, output } from '@angular/core';
import type { Project } from '@backend/domain';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';

/** The title row of a project card: collapse, and its menu. */
@Component({
  selector: 'app-project-header',
  imports: [Icon, IconButton],
  template: `
    <button type="button" class="title" [attr.aria-expanded]="expanded()" (click)="toggled.emit()">
      <app-icon [name]="expanded() ? 'chevronDown' : 'chevronRight'" [size]="12" />
      <app-icon name="folder" [size]="15" class="folder" />
      <span class="name">{{ project().name }}</span>
      @if (!project().gitRepository) {
        <span class="badge" title="Not a git repository: no worktrees">no git</span>
      }
    </button>
    <app-icon-button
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
      padding: var(--space-2) var(--space-2) var(--space-2) var(--space-3);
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
    .folder {
      color: var(--color-accent);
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
    app-icon-button {
      opacity: 0;
      transition: opacity var(--duration-fast);
    }
    :host:hover app-icon-button,
    :host:focus-within app-icon-button {
      opacity: 1;
    }
  `,
})
export class ProjectHeader {
  readonly project = input.required<Project>();
  readonly expanded = input.required<boolean>();
  readonly toggled = output<void>();
  readonly menuRequested = output<MouseEvent>();
}

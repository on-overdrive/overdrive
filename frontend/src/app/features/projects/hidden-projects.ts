import { Component, inject, signal } from '@angular/core';
import { ProjectsStore } from '@core/workspace/projects-store';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { ProjectAvatar } from '@shared/project-avatar';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The hidden projects, folded at the bottom of the sidebar. */
@Component({
  selector: 'app-hidden-projects',
  imports: [TranslatePipe, Icon, IconButton, ProjectAvatar],
  template: `
    @if (projects.hidden().length > 0) {
      <button
        type="button"
        class="toggle"
        [attr.aria-expanded]="open()"
        (click)="open.set(!open())"
      >
        <app-icon [name]="open() ? 'chevronDown' : 'chevronRight'" [size]="12" />
        <app-icon name="hide" [size]="14" />
        {{ 'Hidden projects' | t }}
        <span class="count">{{ projects.hidden().length }}</span>
      </button>
      @if (open()) {
        <ul>
          @for (project of projects.hidden(); track project.id) {
            <li>
              <span class="name">
                <app-project-avatar
                  [name]="project.name"
                  [color]="project.avatarColor"
                  [letter]="project.avatarLetter"
                  [size]="16"
                />
                {{ project.name }}
              </span>
              <app-icon-button
                icon="show"
                label="Show the project"
                [size]="14"
                (pressed)="projects.setHidden(project.id, false)"
              />
            </li>
          }
        </ul>
      }
    }
  `,
  styles: `
    :host {
      display: block;
      margin: 0 var(--space-4);
    }
    .toggle {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      width: 100%;
      padding: var(--space-3) var(--space-3);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
      cursor: pointer;
    }
    .toggle:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    .count {
      margin-left: auto;
      font-size: var(--text-xs);
    }
    ul {
      margin: 0;
      padding: 0 0 0 var(--space-7);
      list-style: none;
    }
    li {
      display: flex;
      align-items: center;
      justify-content: space-between;
      color: var(--color-text-muted);
    }
    .name {
      display: inline-flex;
      align-items: center;
      gap: var(--space-3);
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
  `,
})
export class HiddenProjects {
  protected readonly projects = inject(ProjectsStore);
  protected readonly open = signal(false);
}

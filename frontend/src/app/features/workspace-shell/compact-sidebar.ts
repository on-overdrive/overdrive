import { Component, computed, inject, signal } from '@angular/core';
import { TaskKind, TaskStatus, type Project, type ProjectGroup, type Task } from '@backend/domain';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { ToastStore } from '@core/notifications/toast-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { ProjectFilterStore } from '@features/projects/project-filter-store';
import { BranchOpener } from '@features/projects/branch-opener';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { MainWorkspaceItem } from '@features/tasks/main-workspace-item';
import { TaskListItem } from '@features/tasks/task-list-item';
import { taskStatusLabel } from '@features/tasks/task-status-label';
import { defaultAvatarColor } from '@shared/avatar-colors';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button';
import { ProjectAvatar } from '@shared/project-avatar';
import { StatusDot } from '@shared/status-dot';

/** How long the card stays once the pointer leaves, in milliseconds. */
const CLOSE_DELAY = 180;
/** Room kept between the card and the window's edges, in pixels. */
const MARGIN = 8;
/** The card moves up rather than show less than this, in pixels. */
const MINIMUM_CARD_HEIGHT = 160;

interface CompactRow {
  id: string;
  group?: ProjectGroup;
  color: string;
  members: CompactProject[];
}

interface CompactProject {
  project: Project;
  main: Task | undefined;
  worktrees: Task[];
}

/**
 * The sidebar folded to a narrow column: each project's avatar opens its main
 * branch, and a tile under it stands for each of its worktrees.
 */
@Component({
  selector: 'app-compact-sidebar',
  imports: [TranslatePipe, IconButton, ProjectAvatar, StatusDot, MainWorkspaceItem, TaskListItem],
  host: { '(keydown.escape)': 'closePeek()' },
  template: `
    <header class="column-header">
      <app-icon-button
        icon="sidebar"
        label="Expand the sidebar"
        (pressed)="panels.toggleCompactSidebar()"
      />
      <app-icon-button
        data-tour="add-project"
        icon="plus"
        label="Add a project"
        (pressed)="openAddMenu($event)"
      />
    </header>
    <nav class="projects" [attr.aria-label]="'Projects' | t">
      @for (row of rows(); track row.id) {
        <div class="entry">
          @if (row.group; as group) {
            <div
              class="group-divider"
              role="separator"
              [title]="group.name"
              [attr.aria-label]="group.name"
            >
              <span class="mark" [style.background]="row.color"></span>
            </div>
          }
          @for (entry of row.members; track entry.project.id) {
            <section
              (mouseenter)="peek(entry.project.id, $event)"
              (mouseleave)="schedulePeekClose()"
              (focusin)="peek(entry.project.id, $event)"
              (focusout)="schedulePeekClose()"
            >
              <button
                type="button"
                class="tile project"
                [class.selected]="entry.main?.id === selection.taskId()"
                [title]="entry.project.name"
                [attr.aria-label]="entry.project.name"
                (click)="openMain(entry)"
                (contextmenu)="openMenu($event, entry.project, entry.main)"
              >
                <app-project-avatar
                  [name]="entry.project.name"
                  [color]="entry.project.avatarColor"
                  [letter]="entry.project.avatarLetter"
                  [size]="24"
                />
                @if (entry.main && entry.main.status !== idle) {
                  <span class="badge">
                    <app-status-dot
                      [status]="entry.main.status"
                      [label]="statusLabel(entry.main) | t"
                    />
                  </span>
                }
              </button>
              @for (task of entry.worktrees; track task.id) {
                <button
                  type="button"
                  class="tile task"
                  [class.selected]="task.id === selection.taskId()"
                  [class.attention]="needsAttention(task)"
                  [title]="describe(task)"
                  [attr.aria-label]="describe(task)"
                  (click)="selection.select(task.id)"
                  (contextmenu)="openMenu($event, entry.project, task)"
                >
                  <span class="initials" aria-hidden="true">{{ initials(task.title) }}</span>
                  @if (task.status !== idle) {
                    <span class="badge">
                      <app-status-dot [status]="task.status" [label]="statusLabel(task) | t" />
                    </span>
                  }
                </button>
              }
            </section>
          }
        </div>
      }
    </nav>
    @if (peeked(); as peeked) {
      <div
        class="flyout"
        role="dialog"
        [attr.aria-label]="peeked.entry.project.name"
        [style.top.px]="peeked.top"
        [style.left.px]="peeked.left"
        [style.max-height.px]="peeked.maximumHeight"
        (mouseenter)="cancelPeekClose()"
        (mouseleave)="schedulePeekClose()"
        (focusin)="cancelPeekClose()"
        (focusout)="schedulePeekClose()"
      >
        <header class="flyout-header">
          <app-project-avatar
            [name]="peeked.entry.project.name"
            [color]="peeked.entry.project.avatarColor"
            [letter]="peeked.entry.project.avatarLetter"
            [size]="18"
          />
          <span class="name">{{ peeked.entry.project.name }}</span>
          <app-icon-button
            icon="plus"
            label="New task"
            [size]="14"
            (pressed)="newTask(peeked.entry.project)"
          />
        </header>
        <ul>
          @if (peeked.entry.main; as main) {
            <li>
              <app-main-workspace-item
                [task]="main"
                [project]="peeked.entry.project"
                [selected]="main.id === selection.taskId()"
                (chosen)="chooseMain(main)"
                (contextmenu)="openMenu($event, peeked.entry.project, main)"
              />
            </li>
          }
          @for (task of peeked.entry.worktrees; track task.id) {
            <li class="worktree">
              <app-task-list-item
                [task]="task"
                [selected]="task.id === selection.taskId()"
                (chosen)="choose(task.id)"
                (renamed)="rename(task.id, $event)"
                (contextmenu)="openMenu($event, peeked.entry.project, task)"
              />
            </li>
          }
        </ul>
      </div>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      align-items: center;
      min-height: 0;
      padding-bottom: var(--space-3);
      background: var(--color-window);
    }
    .column-header {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: var(--space-2);
      padding: var(--space-4) 0 var(--space-3);
    }
    .projects {
      display: flex;
      flex: 1;
      flex-direction: column;
      align-items: center;
      gap: var(--space-4);
      width: 100%;
      min-height: 0;
      overflow-y: auto;
      padding-bottom: var(--space-6);
      scrollbar-width: none;
    }
    section {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: var(--space-2);
    }
    .entry {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: var(--space-4);
    }
    .entry + .entry {
      padding-top: var(--space-4);
      border-top: 1px solid var(--color-border);
    }
    /* A group's projects stay together under a small mark in its color. */
    .group-divider {
      display: grid;
      place-items: center;
      width: 100%;
    }
    .mark {
      width: 20px;
      height: 3px;
      border-radius: 2px;
    }
    .tile {
      position: relative;
      display: grid;
      place-items: center;
      width: 36px;
      height: 36px;
      padding: 0;
      border: 1px solid transparent;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text-muted);
      cursor: pointer;
    }
    .tile:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    .tile.selected {
      border-color: var(--color-accent);
      background: var(--color-accent-soft);
      color: var(--color-text-strong);
    }
    .task {
      width: 32px;
      height: 32px;
      border-color: var(--color-border);
      background: var(--color-surface);
    }
    .task.attention:not(.selected) {
      border-color: var(--color-status-waiting);
    }
    .initials {
      font-size: var(--text-xs);
      font-weight: 600;
      letter-spacing: 0.02em;
    }
    /* The status sits in a round badge on the corner, clear of the avatar. */
    .badge {
      position: absolute;
      right: -5px;
      bottom: -5px;
      display: grid;
      place-items: center;
      width: 16px;
      height: 16px;
      border-radius: 50%;
      background: var(--color-window);
      pointer-events: none;
    }
    /* The rows of the full sidebar, on a card beside the column. */
    .flyout {
      position: fixed;
      z-index: 105;
      display: flex;
      flex-direction: column;
      width: 300px;
      overflow: hidden;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
      box-shadow: var(--shadow-overlay);
      animation: fly-in 120ms ease-out;
    }
    @keyframes fly-in {
      from {
        opacity: 0;
        transform: translateX(-6px);
      }
    }
    @media (prefers-reduced-motion: reduce) {
      .flyout {
        animation: none;
      }
    }
    .flyout-header {
      display: flex;
      flex: none;
      align-items: center;
      gap: var(--space-3);
      height: 36px;
      padding: 0 var(--space-2) 0 var(--space-4);
      border-bottom: 1px solid var(--color-border);
    }
    .name {
      flex: 1;
      overflow: hidden;
      color: var(--color-text-strong);
      font-size: var(--text-sm);
      font-weight: 600;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .flyout ul {
      margin: 0;
      padding: var(--space-2) var(--space-3) var(--space-3);
      overflow-y: auto;
      list-style: none;
    }
    .worktree {
      margin-left: var(--space-5);
      padding-left: var(--space-3);
      border-left: 1px solid var(--color-border);
    }
  `,
})
export class CompactSidebar {
  protected readonly panels = inject(PanelsStore);
  protected readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);
  private readonly filters = inject(ProjectFilterStore);
  private readonly actions = inject(WorkspaceActions);
  private readonly branches = inject(BranchOpener);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly i18n = inject(I18nStore);
  protected readonly idle = TaskStatus.TaskStatusIdle;

  protected readonly rows = computed<CompactRow[]>(() =>
    this.filters.entries().map((entry) =>
      entry.kind === 'group'
        ? {
            id: entry.group.id,
            group: entry.group,
            color: entry.group.color || defaultAvatarColor(entry.group.name),
            members: entry.projects.map((project) => this.compactProject(project)),
          }
        : { id: entry.project.id, color: '', members: [this.compactProject(entry.project)] },
    ),
  );

  private readonly entries = computed(() => this.rows().flatMap((row) => row.members));

  private compactProject(project: Project): CompactProject {
    return {
      project,
      main: this.tasks.mainOf(project.id),
      worktrees: this.tasks
        .tasks()
        .filter((task) => task.projectId === project.id && task.kind !== TaskKind.TaskKindMain),
    };
  }

  private readonly toasts = inject(ToastStore);
  private readonly peekedProject = signal<{ id: string; top: number; left: number } | undefined>(
    undefined,
  );
  private closeTimer: ReturnType<typeof setTimeout> | undefined;

  /** The project whose workspaces show on the card, where it shows. */
  protected readonly peeked = computed(() => {
    const peeked = this.peekedProject();
    const entry = this.entries().find((candidate) => candidate.project.id === peeked?.id);
    if (!peeked || !entry) {
      return undefined;
    }
    const top = Math.max(MARGIN, Math.min(peeked.top, window.innerHeight - MINIMUM_CARD_HEIGHT));
    return { entry, top, left: peeked.left, maximumHeight: window.innerHeight - top - MARGIN };
  });

  /** Shows the card of a project beside its section of the column. */
  protected peek(projectId: string, event: Event): void {
    this.cancelPeekClose();
    const section = event.currentTarget as HTMLElement;
    const bounds = section.getBoundingClientRect();
    const column = (section.closest('nav') ?? section).getBoundingClientRect();
    this.peekedProject.set({ id: projectId, top: bounds.top - 8, left: column.right + 6 });
  }

  /** Leaves time to move the pointer from the column to the card. */
  protected schedulePeekClose(): void {
    this.cancelPeekClose();
    this.closeTimer = setTimeout(() => this.peekedProject.set(undefined), CLOSE_DELAY);
  }

  protected cancelPeekClose(): void {
    clearTimeout(this.closeTimer);
  }

  protected closePeek(): void {
    this.cancelPeekClose();
    this.peekedProject.set(undefined);
  }

  protected choose(taskId: string): void {
    this.selection.select(taskId);
    this.closePeek();
  }

  protected chooseMain(main: Task): void {
    void this.branches.open(main);
    this.closePeek();
  }

  protected newTask(project: Project): void {
    this.closePeek();
    this.actions.newTask(project);
  }

  protected async rename(taskId: string, title: string): Promise<void> {
    try {
      await this.tasks.rename(taskId, title);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected openMain(entry: CompactProject): void {
    if (entry.main) {
      void this.branches.open(entry.main);
    }
  }

  protected openAddMenu(event: MouseEvent): void {
    this.contextMenu.openBelow(event, this.actions.addProjectItems());
  }

  protected openMenu(event: MouseEvent, project: Project, task?: Task): void {
    this.contextMenu.openAt(event, this.actions.menuFor(project, task));
  }

  protected statusLabel(task: Task): string {
    return taskStatusLabel(task.status);
  }

  protected needsAttention(task: Task): boolean {
    return [TaskStatus.TaskStatusWaitingForInput, TaskStatus.TaskStatusCompleted].includes(
      task.status,
    );
  }

  protected describe(task: Task): string {
    const status = this.statusLabel(task);
    return status ? `${task.title} · ${this.i18n.t(status)}` : task.title;
  }

  /** The first letters of the title's first two words: "fix login redirect" is "FL". */
  protected initials(title: string): string {
    const words = title.split(/[\s\-_/.]+/).filter((word) => /[\p{L}\p{N}]/u.test(word));
    const letters = words.slice(0, 2).map((word) => [...word][0]);
    return (letters.join('') || '·').toUpperCase();
  }
}

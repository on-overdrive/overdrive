import {
  Component,
  computed,
  effect,
  ElementRef,
  inject,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { NgTemplateOutlet } from '@angular/common';
import { Search } from '@backend/features/files/service';
import type { FileMatches, SearchResult } from '@backend/features/files/models';
import { readFailure } from '@core/runtime/failure';
import { PanelsStore } from '@core/workspace/panels-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { ChangeTreePreference, toggledFolder } from '@shared/diff/change-tree-preference';
import { treeRows } from '@shared/diff/change-tree';
import { EmptyState } from '@shared/empty-state';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { splitAtMatch } from './search-highlight';
import { searchPanelState } from './search-panel-state';

/** Milliseconds after the last keystroke before the search starts. */
const SEARCH_DELAY_MILLISECONDS = 250;

/** Searches the text of the files of the workspace and opens a match in the editor. */
@Component({
  selector: 'app-project-search-panel',
  imports: [TranslatePipe, EmptyState, Icon, IconButton, NgTemplateOutlet],
  template: `
    @if (tasks.selectedTask(); as task) {
      <div class="query">
        <input
          #field
          class="text-input"
          type="search"
          [placeholder]="'Search' | t"
          [attr.aria-label]="'Search' | t"
          [value]="text()"
          (input)="text.set($any($event.target).value)"
        />
        <button
          type="button"
          class="toggle"
          [class.active]="caseSensitive()"
          [attr.aria-pressed]="caseSensitive()"
          [title]="'Match case' | t"
          [attr.aria-label]="'Match case' | t"
          (click)="caseSensitive.set(!caseSensitive())"
        >
          Aa
        </button>
        <button
          type="button"
          class="toggle"
          [class.active]="regularExpression()"
          [attr.aria-pressed]="regularExpression()"
          [title]="'Use a regular expression' | t"
          [attr.aria-label]="'Use a regular expression' | t"
          (click)="regularExpression.set(!regularExpression())"
        >
          .*
        </button>
        <app-icon-button
          [icon]="tree() ? 'listView' : 'treeView'"
          [label]="tree() ? 'Show as a list' : 'Show as a tree'"
          [active]="tree()"
          [size]="14"
          (pressed)="treePreference.toggle()"
        />
      </div>
      <div class="results">
        @if (invalidExpression()) {
          <p class="note">{{ 'Invalid expression' | t }}</p>
        } @else if (failure()) {
          <p class="note">{{ failure() }}</p>
        }
        @if (tree()) {
          @for (row of rows(); track row.kind === 'folder' ? 'folder:' + row.path : row.item.path) {
            @if (row.kind === 'folder') {
              <button
                type="button"
                class="folder"
                [style.margin-left.px]="row.depth * 14"
                [attr.aria-expanded]="!collapsedFolders().has(row.path)"
                [title]="row.path"
                (click)="toggleFolder(row.path)"
              >
                <app-icon
                  [name]="collapsedFolders().has(row.path) ? 'chevronRight' : 'chevronDown'"
                  [size]="12"
                />
                <app-icon
                  [name]="collapsedFolders().has(row.path) ? 'folder' : 'folderOpen'"
                  [size]="14"
                />
                <span class="path monospace">{{ row.name }}</span>
                <span class="count">{{ matchCount(row.items) }}</span>
              </button>
            } @else {
              <ng-container
                *ngTemplateOutlet="fileTemplate; context: { $implicit: row.item, depth: row.depth }"
              />
            }
          }
        } @else {
          @for (file of result().files; track file.path) {
            <ng-container
              *ngTemplateOutlet="fileTemplate; context: { $implicit: file, depth: 0 }"
            />
          }
        }
        @if (result().truncated) {
          <p class="note">{{ 'Results truncated' | t }}</p>
        }
        @switch (state()) {
          @case ('idle') {
            <app-empty-state
              icon="search"
              title="Search the workspace"
              description="Type text to find it in the files of this workspace. Ctrl+Shift+F opens this tab."
            />
          }
          @case ('noMatch') {
            <app-empty-state
              icon="search"
              title="No match"
              description="Nothing in the workspace contains this text. Check the case and regular expression options."
            />
          }
        }
      </div>
      <ng-template #fileTemplate let-file let-depth="depth">
        <div [style.margin-left.px]="depth * 14">
          <button type="button" class="file" (click)="toggleFile(file.path)">
            <span class="path monospace">{{ tree() ? baseName(file.path) : file.path }}</span>
            <span class="count">{{ file.lines?.length ?? 0 }}</span>
          </button>
          @if (!collapsedFiles().has(file.path)) {
            @for (line of file.lines ?? []; track line.number) {
              <button type="button" class="line" (click)="open(task.id, file, line.number)">
                <span class="number">{{ line.number }}</span>
                <span class="text monospace">
                  {{ split(line).before }}<mark>{{ split(line).match }}</mark
                  >{{ split(line).after }}
                </span>
              </button>
            }
          }
        </div>
      </ng-template>
    } @else {
      <app-empty-state icon="search" title="Select a workspace to search it" />
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      height: 100%;
      min-height: 0;
    }
    .query {
      display: flex;
      gap: var(--space-2);
      padding: var(--space-3);
    }
    .query .text-input {
      flex: 1;
      min-width: 0;
    }
    .toggle {
      min-width: 28px;
      border: 0;
      border-radius: var(--radius-sm);
      background: transparent;
      color: var(--color-text-subtle);
      font-family: inherit;
      cursor: pointer;
    }
    .toggle.active {
      background: var(--color-active);
      color: var(--color-text-strong);
    }
    .results {
      display: flex;
      flex-direction: column;
      flex: 1;
      min-height: 0;
      overflow: auto;
    }
    .file,
    .folder,
    .line {
      display: flex;
      gap: var(--space-3);
      width: 100%;
      padding: var(--space-1) var(--space-3);
      border: 0;
      background: transparent;
      color: var(--color-text);
      font-family: inherit;
      text-align: left;
      cursor: pointer;
    }
    .folder {
      align-items: center;
      color: var(--color-text-muted);
    }
    .folder .path {
      flex: 1;
    }
    .file {
      justify-content: space-between;
      color: var(--color-text-strong);
      font-weight: 600;
    }
    .file:hover,
    .folder:hover,
    .line:hover {
      background: var(--color-hover);
    }
    .path,
    .text {
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: pre;
    }
    .number,
    .count {
      color: var(--color-text-subtle);
    }
    .line {
      padding-left: var(--space-6);
    }
    mark {
      background: var(--color-active);
      color: inherit;
    }
    .note {
      margin: 0;
      padding: var(--space-3);
      color: var(--color-text-subtle);
    }
  `,
})
export class ProjectSearchPanel {
  protected readonly tasks = inject(TasksStore);
  private readonly panels = inject(PanelsStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly field = viewChild<ElementRef<HTMLInputElement>>('field');

  protected readonly text = signal('');
  protected readonly caseSensitive = signal(false);
  protected readonly regularExpression = signal(false);
  protected readonly result = signal<SearchResult>({ files: [], truncated: false });
  protected readonly invalidExpression = signal(false);
  protected readonly failure = signal('');
  private readonly completed = signal(false);
  protected readonly state = computed(() =>
    searchPanelState({
      text: this.text(),
      completed: this.completed(),
      hasError: this.invalidExpression() || this.failure() !== '',
      fileCount: this.result().files?.length ?? 0,
    }),
  );
  protected readonly collapsedFiles = signal<ReadonlySet<string>>(new Set());
  protected readonly treePreference = inject(ChangeTreePreference);
  protected readonly tree = this.treePreference.tree;
  protected readonly collapsedFolders = signal<ReadonlySet<string>>(new Set());
  protected readonly rows = computed(() =>
    treeRows(this.result().files ?? [], this.collapsedFolders()),
  );
  protected readonly split = splitAtMatch;
  /** Counts the searches started, so that a slow answer never replaces a newer one. */
  private requestCounter = 0;
  /** The running search, cancelled when a newer one starts. */
  private running: ReturnType<typeof Search> | undefined;

  constructor() {
    effect(() => {
      this.panels.searchFocusRequest();
      this.field()?.nativeElement.focus();
    });
    // Results of the previous workspace must not stay on screen, nor be opened in the new one.
    effect(() => {
      void this.tasks.selectedTask()?.id;
      untracked(() =>
        this.show(++this.requestCounter, { files: [], truncated: false }, false, '', false),
      );
    });
    effect((onCleanup) => {
      const taskId = this.tasks.selectedTask()?.id;
      const query = {
        text: this.text(),
        caseSensitive: this.caseSensitive(),
        regularExpression: this.regularExpression(),
      };
      const timer = setTimeout(
        () => untracked(() => void this.search(taskId, query)),
        SEARCH_DELAY_MILLISECONDS,
      );
      onCleanup(() => clearTimeout(timer));
    });
  }

  protected toggleFile(path: string): void {
    this.collapsedFiles.update((collapsed) => {
      const next = new Set(collapsed);
      if (!next.delete(path)) {
        next.add(path);
      }
      return next;
    });
  }

  protected toggleFolder(path: string): void {
    this.collapsedFolders.set(toggledFolder(this.collapsedFolders(), path));
  }

  protected matchCount(files: FileMatches[]): number {
    return files.reduce((sum, file) => sum + (file.lines?.length ?? 0), 0);
  }

  protected baseName(path: string): string {
    return path.slice(path.lastIndexOf('/') + 1);
  }

  protected open(taskId: string, file: FileMatches, line: number): void {
    void this.layouts.openFileTab(taskId, file.path, line);
  }

  private async search(taskId: string | undefined, query: Parameters<typeof Search>[1]) {
    const request = ++this.requestCounter;
    this.running?.cancel();
    if (!taskId || query.text === '') {
      this.show(request, { files: [], truncated: false }, false, '', false);
      return;
    }
    try {
      this.running = Search(taskId, query);
      this.show(request, await this.running, false, '', true);
    } catch (error) {
      const { kind, message } = readFailure(error);
      const invalid = kind === 'invalidInput';
      this.show(request, { files: [], truncated: false }, invalid, invalid ? '' : message, true);
    }
  }

  private show(
    request: number,
    result: SearchResult,
    invalid: boolean,
    failure: string,
    completed: boolean,
  ): void {
    if (request !== this.requestCounter) {
      return;
    }
    this.result.set(result);
    this.invalidExpression.set(invalid);
    this.failure.set(failure);
    this.completed.set(completed);
    this.collapsedFiles.set(new Set());
    this.collapsedFolders.set(new Set());
  }
}

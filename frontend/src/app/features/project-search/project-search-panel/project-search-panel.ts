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
import { EmptyState } from '@shared/empty-state/empty-state';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { splitAtMatch } from '../search-highlight';
import { searchPanelState } from '../search-panel-state';

/** Milliseconds after the last keystroke before the search starts. */
const SEARCH_DELAY_MILLISECONDS = 250;

/** Searches the text of the files of the workspace and opens a match in the editor. */
@Component({
  selector: 'app-project-search-panel',
  imports: [TranslatePipe, EmptyState, Icon, IconButton, NgTemplateOutlet],
  templateUrl: './project-search-panel.html',
  styleUrl: './project-search-panel.css',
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

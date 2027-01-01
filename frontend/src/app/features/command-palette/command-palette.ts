import {
  afterRenderEffect,
  Component,
  computed,
  type ElementRef,
  inject,
  signal,
  viewChild,
} from '@angular/core';
import { Service as ConversationsService } from '@backend/features/conversations';
import { UnpromptedDialogs } from '@core/dialogs/unprompted-dialogs';
import { SSHConnectionsStore } from '@core/integrations/ssh-connections-store';
import { ScriptsStore } from '@core/scripts/scripts-store';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { PanelsStore, type PaletteTab } from '@core/workspace/panels-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { ScriptRunner } from '@features/scripts/script-runner';
import { SSHSessionLauncher } from '@features/scripts/ssh-session-launcher';
import { taskStatusLabel } from '@features/tasks/task-status-label';
import { filterEntries, neighbourTab, PALETTE_TABS, type PaletteEntry } from './palette-entries';
import { PaletteResult } from './palette-result/palette-result';
import { Autofocus } from '@shared/autofocus';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The files tab lists this many matches at most: a worktree can hold thousands. */
const MAXIMUM_FILE_RESULTS = 200;

/** Typed first, it opens the scripts tab, as the palette of an editor does. */
const SCRIPTS_PREFIX = '>';

/**
 * Jump to any task, run any command or script, or open an SSH session by
 * typing a few letters; tabs narrow the list to one kind.
 */
@Component({
  selector: 'app-command-palette',
  imports: [TranslatePipe, PaletteResult, Autofocus],
  templateUrl: './command-palette.html',
  styleUrl: './command-palette.css',
  host: { '(document:keydown.escape)': 'close()' },
})
export class CommandPalette {
  private readonly panels = inject(PanelsStore);
  private readonly commands = inject(CommandRegistry);
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  private readonly selection = inject(SelectionStore);
  private readonly scripts = inject(ScriptsStore);
  private readonly scriptRunner = inject(ScriptRunner);
  private readonly ssh = inject(SSHConnectionsStore);
  private readonly sessions = inject(SSHSessionLauncher);
  private readonly layouts = inject(LayoutsStore);

  protected readonly tabs = PALETTE_TABS;
  protected readonly tab = signal<PaletteTab>(this.panels.paletteTab());
  protected readonly query = signal('');
  protected readonly activeIndex = signal(0);
  /** The files of the workspace on screen, read when the palette opens. */
  private readonly files = signal<string[]>([]);

  /** The entries of each tab but "all", before the query narrows them. */
  private readonly entriesByTab = computed<Record<Exclude<PaletteTab, 'all'>, PaletteEntry[]>>(
    () => ({
      tasks: this.tasks.tasks().map((task) => ({
        identifier: `task:${task.id}`,
        title: task.title,
        detail: `${this.projects.find(task.projectId)?.name ?? ''} · ${task.branch} · ${taskStatusLabel(task.status)}`,
        group: 'Tasks',
        icon: 'branch' as const,
        run: () => this.selection.select(task.id),
      })),
      commands: this.commands.available().map((command) => ({
        identifier: command.identifier,
        title: command.title,
        detail: command.group,
        group: command.group,
        icon: command.icon,
        shortcut: command.shortcut,
        run: command.run,
      })),
      scripts: this.scripts.byRecentRun().map((script) => ({
        identifier: `script:${script.id}`,
        title: script.name,
        detail: [
          this.scripts.interpreter(script.interpreter)?.displayName ?? script.interpreter,
          script.workingDirectory,
        ]
          .filter(Boolean)
          .join(' · '),
        group: 'Scripts',
        icon: 'play' as const,
        run: () => void this.scriptRunner.run(script),
      })),
      ssh: this.ssh.connections().map((connection) => ({
        identifier: `ssh:${connection.id}`,
        title: connection.name,
        detail: connection.user ? `${connection.user}@${connection.host}` : connection.host,
        group: 'SSH',
        icon: 'terminal' as const,
        run: () => void this.sessions.open(connection.id, connection.name),
      })),
      files: this.files().map((path) => ({
        identifier: `file:${path}`,
        title: path.slice(path.lastIndexOf('/') + 1),
        detail: path.slice(0, path.lastIndexOf('/') + 1),
        group: 'Files',
        icon: 'file' as const,
        run: () => void this.layouts.openFileTab(this.selection.taskId(), path, 1),
      })),
    }),
  );

  /** What each tab finds for the query, so every tab can show its count. */
  private readonly matchesByTab = computed(() => {
    const query = this.query();
    const byTab = this.entriesByTab();
    const matches = {
      tasks: filterEntries(byTab.tasks, query),
      commands: filterEntries(byTab.commands, query),
      scripts: filterEntries(byTab.scripts, query),
      ssh: filterEntries(byTab.ssh, query),
      files: filterEntries(byTab.files, query).slice(0, MAXIMUM_FILE_RESULTS),
    };
    return {
      ...matches,
      all: filterEntries(
        [...byTab.tasks, ...byTab.commands, ...byTab.scripts, ...byTab.ssh],
        query,
      ),
    };
  });

  protected readonly results = computed(() => this.matchesByTab()[this.tab()]);
  /** The counts show once a query narrows the tabs, when they say where the matches are. */
  protected readonly counts = computed(() =>
    this.query().trim() ? this.matchesByTab() : undefined,
  );

  private readonly resultList = viewChild.required<ElementRef<HTMLElement>>('resultList');

  constructor() {
    inject(UnpromptedDialogs).trackOpenDialog();
    void this.loadFiles();
    // WebKit leaves the old lines painted when the list shrinks, until the
    // window is redrawn: taking the list out of the layout for a moment makes
    // it paint the list again.
    afterRenderEffect(() => {
      this.results();
      const list = this.resultList().nativeElement;
      list.style.display = 'none';
      void list.offsetHeight;
      list.style.display = '';
    });
  }

  /** Folders end with a slash: only files are offered. */
  private async loadFiles(): Promise<void> {
    const taskId = this.selection.taskId();
    if (taskId) {
      const entries = (await ConversationsService.Files(taskId)) ?? [];
      this.files.set(entries.filter((entry) => !entry.endsWith('/')));
    }
  }

  protected search(query: string): void {
    if (query.trimStart().startsWith(SCRIPTS_PREFIX)) {
      this.tab.set('scripts');
      query = query.trimStart().slice(SCRIPTS_PREFIX.length).trimStart();
    }
    this.query.set(query);
    this.activeIndex.set(0);
  }

  protected selectTab(tab: PaletteTab): void {
    this.tab.set(tab);
    this.activeIndex.set(0);
  }

  protected switchTab(offset: number, event: Event): void {
    event.preventDefault();
    this.selectTab(neighbourTab(this.tab(), offset));
  }

  protected move(offset: number, event: Event): void {
    event.preventDefault();
    const count = this.results().length;
    if (count > 0) {
      this.activeIndex.set((this.activeIndex() + offset + count) % count);
    }
  }

  protected choose(index = this.activeIndex()): void {
    const entry = this.results()[index];
    this.close();
    entry?.run();
  }

  protected close(): void {
    this.panels.paletteOpen.set(false);
  }
}

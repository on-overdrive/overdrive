import { signal } from '@angular/core';
import { Service as ConversationsService, type Command } from '@backend/features/conversations';
import type { Suggestion } from './chat-suggestions/chat-suggestions';
import {
  baseName,
  folderOf,
  outsideQuery,
  rankCommands,
  rankEntries,
  rankFiles,
  type CompletionTrigger,
} from './completion';
import { fileMention } from './file-mention';

/** How long the commands, and the files of the worktree, are reused for completion. */
const COMPLETIONS_LIFETIME_MILLISECONDS = 20_000;

/** How many completions show at most: files, and commands while only / is typed. */
const SUGGESTION_LIMIT = 50;

/** How many command completions show at most once a letter follows the /. */
const COMMAND_SUGGESTION_LIMIT = 5;

/** The suggestion that goes up to the folder above. */
const PARENT_FOLDER = '../';

/** The agent a composer writes to, which the completions are read for. */
export interface CompletionSource {
  taskId: () => string;
  terminalId: () => string;
  provider: () => string;
  /** What a query mentions besides the files, shown before them. */
  mentions?: (query: string) => Suggestion[];
}

/**
 * The completions of the / or @ being typed: the commands of the agent, the
 * files of the worktree, or the entries of a folder outside it. The lists are
 * read when needed and reused for a while.
 */
export class ComposerCompletion {
  /** The / or @ being completed, if any. */
  readonly trigger = signal<CompletionTrigger | undefined>(undefined);
  readonly suggestions = signal<Suggestion[]>([]);
  readonly active = signal(0);
  readonly loading = signal(false);
  /** The commands and files read, with the agent or task they are of. */
  private commands: { of: string; list: Command[]; readAt: number } | undefined;
  private files: { of: string; list: string[]; readAt: number } | undefined;
  /** The entries of the folders outside the worktree, by task and folder. */
  private readonly folders = new Map<string, { list: string[]; readAt: number }>();

  constructor(
    private readonly source: CompletionSource,
    private readonly failed: (error: unknown) => void,
  ) {}

  /** Shows the completions of a trigger, or closes them without one. */
  show(trigger: CompletionTrigger | undefined): void {
    const previous = this.trigger();
    this.trigger.set(trigger);
    if (!trigger) {
      this.suggestions.set([]);
      return;
    }
    if (previous?.kind !== trigger.kind || previous.query !== trigger.query) {
      this.active.set(0);
    }
    this.suggestions.set(this.suggestionsFor(trigger));
    void this.load(trigger);
  }

  close(): void {
    this.show(undefined);
  }

  /** Moves the highlight down, or up for a negative step, around the list. */
  move(step: number): void {
    const count = this.suggestions().length;
    if (count > 0) {
      this.active.set((this.active() + step + count) % count);
    }
  }

  /**
   * Moves in or takes the open completions with a key; returns whether the
   * key served.
   */
  handleKey(event: KeyboardEvent, choose: (suggestion: Suggestion | undefined) => void): boolean {
    switch (event.key) {
      case 'ArrowDown':
      case 'ArrowUp':
        event.preventDefault();
        this.move(event.key === 'ArrowDown' ? 1 : -1);
        return true;
      case 'Enter':
      case 'Tab':
        if (this.suggestions().length > 0 && !event.shiftKey) {
          event.preventDefault();
          choose(this.chosen());
          return true;
        }
        return false;
      case 'Escape':
        event.preventDefault();
        event.stopPropagation();
        this.close();
        return true;
    }
    return false;
  }

  /** The highlighted completion. */
  chosen(): Suggestion | undefined {
    return this.suggestions()[this.active()];
  }

  /** The commands of the agent shown, empty until they are read. */
  knownCommands(): Command[] {
    return this.commands?.of === this.commandsKey() ? this.commands.list : [];
  }

  private suggestionsFor(trigger: CompletionTrigger): Suggestion[] {
    if (trigger.kind === 'command') {
      const limit = trigger.query ? COMMAND_SUGGESTION_LIMIT : SUGGESTION_LIMIT;
      return rankCommands(this.knownCommands(), trigger.query, limit).map((command) => ({
        key: command.name,
        icon: command.source === 'skill' ? 'sparkle' : 'terminal',
        label: '/' + command.name,
        detail: command.argument,
        hint: command.description,
        insert: '/' + command.name,
        continues: false,
      }));
    }
    const mentions = this.source.mentions?.(trigger.query) ?? [];
    if (!this.source.taskId()) {
      return mentions;
    }
    const outside = outsideQuery(trigger.query);
    if (outside) {
      const entries = this.folders.get(this.folderKey(outside.folder))?.list ?? [];
      return rankEntries(entries, outside.name, SUGGESTION_LIMIT).map((entry) =>
        fileSuggestion(outside.folder + entry, entry, outside.folder),
      );
    }
    const files = rankFiles(
      this.files?.of === this.source.taskId() ? this.files.list : [],
      trigger.query,
      SUGGESTION_LIMIT,
    );
    // At the top of the worktree, the folder above shows the way out of it.
    const paths = trigger.query === '' ? [PARENT_FOLDER, ...files] : files;
    return [
      ...mentions,
      ...paths.map((path) => fileSuggestion(path, baseName(path), folderOf(path))),
    ];
  }

  private folderKey(folder: string): string {
    return `${this.source.taskId()}:${folder}`;
  }

  /** The agent the commands are read for: each conversation lists its own skills. */
  private commandsKey(): string {
    return `${this.source.taskId()}:${this.source.terminalId()}:${this.source.provider()}`;
  }

  /**
   * Reads the commands, the files, or the entries of a folder outside the
   * worktree, again when they may have changed: the agent tells its skills
   * once it receives a first message.
   */
  private async load(trigger: CompletionTrigger): Promise<void> {
    const kind = trigger.kind;
    const commandsOf = this.commandsKey();
    const taskId = this.source.taskId();
    if (!taskId) {
      return;
    }
    const outside = kind === 'file' ? outsideQuery(trigger.query) : undefined;
    if (outside) {
      await this.loadFolder(outside.folder);
      return;
    }
    const stale =
      kind === 'command'
        ? this.commands?.of !== commandsOf ||
          Date.now() - this.commands.readAt > COMPLETIONS_LIFETIME_MILLISECONDS
        : this.files?.of !== taskId ||
          Date.now() - this.files.readAt > COMPLETIONS_LIFETIME_MILLISECONDS;
    if (!stale || this.loading()) {
      return;
    }
    this.loading.set(true);
    try {
      if (kind === 'command') {
        const list =
          (await ConversationsService.Commands(
            taskId,
            this.source.terminalId(),
            this.source.provider(),
          )) ?? [];
        this.commands = { of: commandsOf, list, readAt: Date.now() };
      } else {
        const list = (await ConversationsService.Files(taskId)) ?? [];
        this.files = { of: taskId, list, readAt: Date.now() };
      }
    } catch (error) {
      this.failed(error);
      // A failure is not retried at every key, only once the list would be stale.
      if (kind === 'command') {
        this.commands = { of: commandsOf, list: [], readAt: Date.now() };
      } else {
        this.files = { of: this.source.taskId(), list: [], readAt: Date.now() };
      }
    } finally {
      this.loading.set(false);
    }
    this.refresh();
  }

  /** Reads the entries of a folder outside the worktree, such as "../". */
  private async loadFolder(folder: string): Promise<void> {
    const key = this.folderKey(folder);
    const cached = this.folders.get(key);
    const stale = !cached || Date.now() - cached.readAt > COMPLETIONS_LIFETIME_MILLISECONDS;
    // Typing ".." names no folder yet: it only offers the one above.
    if (folder === '' || !stale || this.loading()) {
      return;
    }
    this.loading.set(true);
    let list: string[] = [];
    try {
      list = (await ConversationsService.FolderEntries(this.source.taskId(), folder)) ?? [];
    } catch (error) {
      this.failed(error);
    } finally {
      this.loading.set(false);
    }
    this.folders.set(key, { list, readAt: Date.now() });
    this.refresh();
  }

  /** Shows the suggestions of what is typed now, which may need another list. */
  private refresh(): void {
    const trigger = this.trigger();
    if (trigger) {
      this.suggestions.set(this.suggestionsFor(trigger));
      void this.load(trigger);
    }
  }
}

function fileSuggestion(path: string, label: string, detail: string): Suggestion {
  const folder = path.endsWith('/');
  const mention = fileMention(path, '');
  return {
    key: path,
    icon: folder ? 'folder' : 'file',
    label,
    detail,
    hint: '',
    insert: mention,
    // Inside a folder, the completion goes on with its files.
    continues: folder && !mention.startsWith('@"'),
  };
}

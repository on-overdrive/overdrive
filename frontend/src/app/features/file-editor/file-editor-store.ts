import { Injectable, signal, type WritableSignal } from '@angular/core';
import { Read, Write } from '@backend/features/files/service';
import { readFailure } from '@core/runtime/failure';

interface FileEntry {
  text: WritableSignal<string>;
  savedText: WritableSignal<string>;
  version: WritableSignal<string>;
}

/** The text of the files open in tabs, with what was last saved to disk. */
@Injectable({ providedIn: 'root' })
export class FileEditorStore {
  private readonly entries = signal<ReadonlyMap<string, FileEntry>>(new Map());

  text(taskId: string, filePath: string): string | undefined {
    return this.entries().get(keyOf(taskId, filePath))?.text();
  }

  savedText(taskId: string, filePath: string): string | undefined {
    return this.entries().get(keyOf(taskId, filePath))?.savedText();
  }

  version(taskId: string, filePath: string): string | undefined {
    return this.entries().get(keyOf(taskId, filePath))?.version();
  }

  isDirty(taskId: string, filePath: string): boolean {
    const entry = this.entries().get(keyOf(taskId, filePath));
    return entry !== undefined && entry.text() !== entry.savedText();
  }

  /** Reads the file unless it is already open, so reopening a tab keeps its edits. */
  async load(taskId: string, filePath: string): Promise<void> {
    if (this.entries().has(keyOf(taskId, filePath))) {
      return;
    }
    const content = await Read(taskId, filePath);
    const entry: FileEntry = {
      text: signal(content.text),
      savedText: signal(content.text),
      version: signal(content.version),
    };
    this.entries.update((entries) => new Map(entries).set(keyOf(taskId, filePath), entry));
  }

  /** Reads the file again and drops the edits, or keeps them when `onlyIfClean` and the user typed meanwhile. */
  async reload(taskId: string, filePath: string, onlyIfClean = false): Promise<boolean> {
    const content = await Read(taskId, filePath);
    const entry = this.entries().get(keyOf(taskId, filePath));
    if (onlyIfClean && this.isDirty(taskId, filePath)) {
      return false;
    }
    entry?.text.set(content.text);
    entry?.savedText.set(content.text);
    entry?.version.set(content.version);
    return true;
  }

  /** Takes the version found on disk, so the next save overwrites it (or recreates a deleted file). */
  adoptVersion(taskId: string, filePath: string, version: string): void {
    this.entries().get(keyOf(taskId, filePath))?.version.set(version);
  }

  edit(taskId: string, filePath: string, text: string): void {
    this.entries().get(keyOf(taskId, filePath))?.text.set(text);
  }

  /** Writes the file; a file changed on disk since it was read is a conflict, other failures throw. */
  async save(taskId: string, filePath: string): Promise<'saved' | 'conflict'> {
    const entry = this.entries().get(keyOf(taskId, filePath));
    if (!entry) {
      return 'saved';
    }
    const text = entry.text();
    try {
      entry.version.set(await Write(taskId, filePath, text, entry.version()));
    } catch (error) {
      if (readFailure(error).kind === 'conflict') {
        return 'conflict';
      }
      throw error;
    }
    entry.savedText.set(text);
    return 'saved';
  }

  forget(taskId: string, filePath: string): void {
    this.entries.update((entries) => {
      const remaining = new Map(entries);
      remaining.delete(keyOf(taskId, filePath));
      return remaining;
    });
  }
}

function keyOf(taskId: string, filePath: string): string {
  return `${taskId}:${filePath}`;
}

import { Injectable, signal } from '@angular/core';

const PREVIEW_STORAGE_KEY = 'overdrive.markdown-preview';
const MARKDOWN_FILE = /\.(md|markdown|mdown|mkd)$/i;

export function isMarkdown(filePath: string): boolean {
  return MARKDOWN_FILE.test(filePath);
}

/** Whether Markdown files show as a preview or as their text, kept on this computer. */
@Injectable({ providedIn: 'root' })
export class MarkdownPreviewPreference {
  readonly preview = signal(readPreview());

  set(preview: boolean): void {
    this.preview.set(preview);
    try {
      localStorage.setItem(PREVIEW_STORAGE_KEY, String(preview));
    } catch {
      // Without storage, the choice lasts until the window closes.
    }
  }
}

function readPreview(): boolean {
  try {
    return localStorage.getItem(PREVIEW_STORAGE_KEY) === 'true';
  } catch {
    return false;
  }
}

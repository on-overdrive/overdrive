import {
  Component,
  DestroyRef,
  ElementRef,
  afterNextRender,
  effect,
  inject,
  input,
  signal,
  viewChild,
} from '@angular/core';
import type { Task } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { readFailure } from '@core/runtime/failure';
import { matchesShortcut } from '@core/shortcuts/shortcut-format';
import { LayoutsStore } from '@features/layout/layouts-store';
import { EmptyState } from '@shared/empty-state';
import type { MountedEditor } from '@shared/code-editor-setup';
import { FileEditorStore } from './file-editor-store';
import { languageFor } from './file-language';

/** A file of a workspace, shown in a tab and saved with Mod+S. */
@Component({
  selector: 'app-file-tab-view',
  imports: [EmptyState],
  host: { '(keydown)': 'saveOnShortcut($event)' },
  template: `
    @if (refusal(); as message) {
      <app-empty-state icon="file" title="This file cannot be opened" [description]="message" />
    } @else {
      <div #editorHost class="editor"></div>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex: 1;
      min-width: 0;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
      overflow: hidden;
    }
    .editor {
      flex: 1;
      min-width: 0;
      overflow: hidden;
    }
  `,
})
export class FileTabView {
  readonly task = input.required<Task>();
  readonly filePath = input.required<string>();

  private readonly store = inject(FileEditorStore);
  private readonly toasts = inject(ToastStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly editorHost = viewChild<ElementRef<HTMLElement>>('editorHost');
  private readonly editor = signal<MountedEditor | undefined>(undefined);
  /** Why the file cannot be shown, such as a binary file or one above 5 MB. */
  protected readonly refusal = signal<string | undefined>(undefined);

  constructor() {
    const destroyRef = inject(DestroyRef);
    afterNextRender(() => void this.open(destroyRef));
    effect(() => {
      const revealed = this.layouts.revealedLine();
      const isForThisFile =
        revealed?.taskId === this.task().id && revealed.filePath === this.filePath();
      if (revealed && isForThisFile) {
        this.editor()?.scrollToLine(revealed.line);
      }
    });
    destroyRef.onDestroy(() => this.editor()?.destroy());
  }

  protected async saveOnShortcut(event: KeyboardEvent): Promise<void> {
    if (!matchesShortcut(event, 'Mod+S')) {
      return;
    }
    event.preventDefault();
    try {
      await this.store.save(this.task().id, this.filePath());
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  private async open(destroyRef: DestroyRef): Promise<void> {
    const taskId = this.task().id;
    const filePath = this.filePath();
    try {
      await this.store.load(taskId, filePath);
    } catch (error) {
      this.refusal.set(readFailure(error).message);
      return;
    }
    const { mountEditor } = await import('@shared/code-editor-setup');
    const language = await languageFor(filePath);
    const host = this.editorHost();
    if (destroyRef.destroyed || !host) {
      return;
    }
    const mounted = mountEditor(host.nativeElement, {
      value: this.store.text(taskId, filePath) ?? '',
      language: '',
      label: filePath,
      changed: (text) => this.store.edit(taskId, filePath, text),
    });
    mounted.setLanguageExtension(language);
    this.editor.set(mounted);
  }
}

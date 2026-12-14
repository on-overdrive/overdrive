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
import { Version } from '@backend/features/files/service';
import { ToastStore } from '@core/notifications/toast-store';
import { readFailure } from '@core/runtime/failure';
import { matchesShortcut } from '@core/shortcuts/shortcut-format';
import { LayoutsStore } from '@features/layout/layouts-store';
import { EmptyState } from '@shared/empty-state';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { MountedEditor } from '@shared/code-editor-setup';
import { FileEditorStore } from './file-editor-store';
import { reactionToDiskVersion } from './disk-change';
import { languageFor } from './file-language';

const DISK_CHECK_INTERVAL_MILLISECONDS = 2000;

/** A file of a workspace, shown in a tab and saved with Mod+S. */
@Component({
  selector: 'app-file-tab-view',
  imports: [EmptyState, TranslatePipe],
  host: { '(keydown)': 'saveOnShortcut($event)' },
  template: `
    @if (refusal(); as message) {
      <app-empty-state icon="file" title="This file cannot be opened" [description]="message" />
    } @else {
      @if (banner(); as kind) {
        <div class="banner" role="alert">
          @if (kind === 'changed') {
            <span>{{ 'The file changed on disk' | t }}</span>
            <button type="button" (click)="reload()">{{ 'Reload' | t }}</button>
            <button type="button" (click)="keepMine()">{{ 'Keep mine' | t }}</button>
          } @else {
            <span>{{ 'The file was deleted' | t }}</span>
          }
        </div>
      }
      <div #editorHost class="editor"></div>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      flex: 1;
      min-width: 0;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
      overflow: hidden;
    }
    .banner {
      display: flex;
      align-items: center;
      gap: var(--space-2);
      padding: var(--space-2) var(--space-3);
      border-bottom: 1px solid var(--color-border);
      background: var(--color-field);
      color: var(--color-warning);
      font-size: var(--text-sm);
    }
    .banner span {
      flex: 1;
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
  /** What the user must decide about the file on disk, if anything. */
  protected readonly banner = signal<'changed' | 'deleted' | undefined>(undefined);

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
      const outcome = await this.store.save(this.task().id, this.filePath());
      this.banner.set(outcome === 'conflict' ? 'changed' : undefined);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async reload(): Promise<void> {
    await this.store.reload(this.task().id, this.filePath());
    this.showStoredText();
  }

  protected async keepMine(): Promise<void> {
    this.store.adoptVersion(
      this.task().id,
      this.filePath(),
      await Version(this.task().id, this.filePath()),
    );
    this.banner.set(undefined);
  }

  private showStoredText(): void {
    this.editor()?.setValue(this.store.text(this.task().id, this.filePath()) ?? '');
    this.banner.set(undefined);
  }

  /** Compares the version on disk with the one read, and reacts. */
  private async checkDisk(): Promise<void> {
    const taskId = this.task().id;
    const filePath = this.filePath();
    const state = {
      version: this.store.version(taskId, filePath) ?? '',
      dirty: this.store.isDirty(taskId, filePath),
    };
    const diskVersion = await Version(taskId, filePath);
    const reaction = reactionToDiskVersion(state, diskVersion);
    if (reaction === 'reload') {
      await this.reload();
    } else if (reaction === 'changedBanner') {
      this.banner.set('changed');
    } else if (reaction === 'deletedBanner') {
      this.store.adoptVersion(taskId, filePath, '');
      this.banner.set('deleted');
    }
  }

  private watchDisk(destroyRef: DestroyRef): void {
    const check = () => void this.checkDisk().catch(() => undefined);
    const timer = setInterval(check, DISK_CHECK_INTERVAL_MILLISECONDS);
    window.addEventListener('focus', check);
    destroyRef.onDestroy(() => {
      clearInterval(timer);
      window.removeEventListener('focus', check);
    });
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
    this.watchDisk(destroyRef);
  }
}

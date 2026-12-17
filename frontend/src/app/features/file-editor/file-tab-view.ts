import {
  Component,
  DestroyRef,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  effect,
  inject,
  input,
  signal,
  untracked,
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
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import type { MountedEditor } from '@shared/code-editor-setup';
import { FileEditorStore } from './file-editor-store';
import { reactionToDiskVersion } from './disk-change';
import { languageFor } from './file-language';
import { MarkdownPreview } from './markdown-preview';
import { MarkdownPreviewPreference, isMarkdown } from './markdown-preview-preference';

const DISK_CHECK_INTERVAL_MILLISECONDS = 2000;

const MODES: SegmentOption<'edit' | 'preview'>[] = [
  { value: 'edit', label: 'Edit' },
  { value: 'preview', label: 'Preview' },
];

/** A file of a workspace, shown in a tab and saved with Mod+S. */
@Component({
  selector: 'app-file-tab-view',
  imports: [EmptyState, MarkdownPreview, SegmentedControl, TranslatePipe],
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
      @if (markdown()) {
        <div class="modes">
          <app-segmented-control
            [options]="modes"
            [value]="previewing() ? 'preview' : 'edit'"
            (valueChange)="showPreview($event === 'preview')"
          />
        </div>
      }
      <!-- Hidden rather than removed: the editor keeps its history and its place. -->
      <div #editorHost class="editor" [hidden]="previewing()"></div>
      @if (previewing()) {
        @defer (on immediate) {
          <app-markdown-preview
            class="preview"
            [text]="text()"
            [filePath]="filePath()"
            (fileRequested)="openLinked($event)"
          />
        }
      }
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
    .modes {
      display: flex;
      justify-content: flex-end;
      padding: var(--space-2) var(--space-3);
      border-bottom: 1px solid var(--color-border);
    }
    .preview {
      flex: 1;
      min-height: 0;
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
  private bannerDiskVersion = '';
  private checking = false;
  private saving = false;
  /** What the user must decide about the file on disk, if anything. */
  protected readonly banner = signal<'changed' | 'deleted' | undefined>(undefined);

  private readonly preference = inject(MarkdownPreviewPreference);
  /** A line was asked for, which only the text shows, whatever the preference. */
  private readonly lineRequested = signal(false);
  protected readonly modes = MODES;
  protected readonly markdown = computed(() => isMarkdown(this.filePath()));
  protected readonly previewing = computed(
    () => this.markdown() && this.preference.preview() && !this.lineRequested(),
  );
  protected readonly text = computed(() => this.store.text(this.task().id, this.filePath()) ?? '');

  constructor() {
    const destroyRef = inject(DestroyRef);
    const injector = inject(Injector);
    afterNextRender(() => void this.open(destroyRef));
    effect(() => {
      const revealed = this.layouts.revealedLine();
      const editor = this.editor();
      const isForThisFile =
        revealed?.taskId === this.task().id && revealed.filePath === this.filePath();
      if (revealed && editor && isForThisFile) {
        untracked(() => {
          this.layouts.revealedLine.set(undefined);
          // Opening a file without looking for a line asks for its first one.
          if (this.previewing() && revealed.line > 1) {
            this.lineRequested.set(true);
            afterNextRender(() => editor.scrollToLine(revealed.line), { injector });
          } else {
            editor.scrollToLine(revealed.line);
          }
        });
      }
    });
    destroyRef.onDestroy(() => this.editor()?.destroy());
  }

  protected showPreview(preview: boolean): void {
    this.lineRequested.set(false);
    this.preference.set(preview);
  }

  protected openLinked(filePath: string): void {
    void this.layouts.openFileTab(this.task().id, filePath, 1);
  }

  protected async saveOnShortcut(event: KeyboardEvent): Promise<void> {
    if (!matchesShortcut(event, 'Mod+S')) {
      return;
    }
    event.preventDefault();
    if (this.saving) {
      return;
    }
    this.saving = true;
    try {
      const outcome = await this.store.save(this.task().id, this.filePath());
      if (outcome === 'conflict') {
        this.raiseChangedBanner(await Version(this.task().id, this.filePath()));
      } else {
        this.banner.set(undefined);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.saving = false;
    }
  }

  protected async reload(): Promise<void> {
    await this.store.reload(this.task().id, this.filePath());
    this.showStoredText();
  }

  /** Adopts the version the banner was raised for: a later change on disk conflicts again. */
  protected keepMine(): void {
    this.store.adoptVersion(this.task().id, this.filePath(), this.bannerDiskVersion);
    this.banner.set(undefined);
  }

  private showStoredText(): void {
    this.editor()?.setValue(this.store.text(this.task().id, this.filePath()) ?? '');
    this.banner.set(undefined);
  }

  private raiseChangedBanner(diskVersion: string): void {
    this.bannerDiskVersion = diskVersion;
    this.banner.set('changed');
  }

  /** Compares the version on disk with the one read, and reacts; one check at a time. */
  private async checkDisk(): Promise<void> {
    if (this.checking) {
      return;
    }
    this.checking = true;
    try {
      await this.reactToDisk();
    } finally {
      this.checking = false;
    }
  }

  private async reactToDisk(): Promise<void> {
    const taskId = this.task().id;
    const filePath = this.filePath();
    const diskVersion = await Version(taskId, filePath);
    if (this.saving) {
      return;
    }
    const state = {
      version: this.store.version(taskId, filePath) ?? '',
      dirty: this.store.isDirty(taskId, filePath),
    };
    const reaction = reactionToDiskVersion(state, diskVersion);
    if (reaction === 'reload') {
      const reloaded = await this.store.reload(taskId, filePath, true);
      if (reloaded) {
        this.showStoredText();
      } else {
        this.raiseChangedBanner(diskVersion);
      }
    } else if (reaction === 'changedBanner') {
      // Keep mine must adopt the version the user was warned about, so a banner on screen stays as is.
      if (this.banner() !== 'changed') {
        this.raiseChangedBanner(diskVersion);
      }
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

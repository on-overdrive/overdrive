import { Component, effect, inject, input, signal, untracked } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { ImagePreview } from '@shared/image-preview/image-preview';
import { TestListsStore } from '../test-lists-store';

/** The images the backend takes. */
const IMAGE_TYPES = 'image/png,image/jpeg,image/gif,image/webp';

/** The screenshots of a case that fails, for its agent to look at. */
@Component({
  selector: 'app-test-screenshots',
  imports: [TranslatePipe, Icon, ImagePreview],
  templateUrl: './test-screenshots.html',
  styleUrl: './test-screenshots.css',
})
export class TestScreenshots {
  private readonly store = inject(TestListsStore);

  readonly taskId = input.required<string>();
  readonly caseId = input.required<number>();
  readonly names = input.required<readonly string[]>();
  readonly editable = input(false);

  protected readonly types = IMAGE_TYPES;
  /** What each name shows, once read. */
  protected readonly sources = signal<Readonly<Record<string, string>>>({});
  protected readonly previewed = signal('');

  constructor() {
    effect(() => {
      const names = this.names();
      untracked(() => names.forEach((name) => void this.load(name)));
    });
  }

  private async load(name: string): Promise<void> {
    if (!(name in this.sources())) {
      this.sources.update((sources) => ({ ...sources, [name]: '' }));
      const source = await this.store.screenshot(this.taskId(), name);
      this.sources.update((sources) => ({ ...sources, [name]: source }));
    }
  }

  protected choose(field: HTMLInputElement): void {
    this.add([...(field.files ?? [])]);
    // The same file can be chosen again.
    field.value = '';
  }

  add(files: readonly File[]): void {
    for (const file of files) {
      void this.store.addScreenshot(this.taskId(), this.caseId(), file);
    }
  }

  protected remove(name: string): void {
    void this.store.removeScreenshot(this.taskId(), this.caseId(), name);
  }
}

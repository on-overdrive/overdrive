import { Component, computed, DestroyRef, inject, input, signal, viewChild } from '@angular/core';
import { TestResult, type TestCase as Case } from '@backend/features/workflows';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { Icon } from '@shared/icon/icon';
import { TestCaseForm } from '../test-case-form/test-case-form';
import { TestListsStore, type TestWords } from '../test-lists-store';
import { TestScreenshots } from '../test-screenshots/test-screenshots';

/** A case the user tries: they tick it, or tell what happens instead. */
@Component({
  selector: 'app-test-case',
  imports: [TranslatePipe, Icon, IconButton, TestCaseForm, TestScreenshots],
  templateUrl: './test-case.html',
  styleUrl: './test-case.css',
  host: { '[class.failed]': 'failed()' },
})
export class TestCase {
  private readonly store = inject(TestListsStore);
  private readonly i18n = inject(I18nStore);

  readonly taskId = input.required<string>();
  readonly test = input.required<Case>();
  readonly editable = input(false);

  private readonly screenshots = viewChild(TestScreenshots);
  protected readonly editing = signal(false);
  /** The note as typed, until it is saved. */
  private typed: string | undefined;

  protected readonly passed = computed(() => this.test().result === TestResult.TestPassed);
  protected readonly failed = computed(() => this.test().result === TestResult.TestFailed);
  /** What the user has to know of a result from before the last changes. */
  protected readonly mark = computed(() => {
    const { before, kept } = this.test();
    if (before) {
      const failed = before === TestResult.TestFailed;
      return this.i18n.t(
        failed ? 'It failed before: check again' : 'It passed before: check again',
      );
    }
    return kept ? this.i18n.t('Checked before the last changes') : '';
  });
  protected readonly markId = computed(() => `test-case-mark-${this.test().id}`);

  constructor() {
    inject(DestroyRef).onDestroy(() => this.saveNote());
  }

  protected async tick(field: HTMLInputElement): Promise<void> {
    if (!(await this.check(field.checked ? TestResult.TestPassed : TestResult.$zero))) {
      // Nothing changed for the template, which would leave the box as clicked.
      field.checked = this.passed();
    }
  }

  protected toggleFailed(): void {
    void this.check(this.failed() ? TestResult.$zero : TestResult.TestFailed);
  }

  private check(result: TestResult): Promise<boolean> {
    const note = this.typed ?? this.test().note;
    this.typed = undefined;
    return this.store.check(this.taskId(), this.test().id, result, note);
  }

  protected type(note: string): void {
    this.typed = note;
  }

  /** Saves what was typed, also when the view closes before the field is left. */
  protected saveNote(): void {
    if (this.typed !== undefined && this.failed() && this.typed.trim() !== this.test().note) {
      void this.check(TestResult.TestFailed);
    }
    this.typed = undefined;
  }

  /** Takes the images of the clipboard, unless it also holds text, which the field takes. */
  protected paste(event: ClipboardEvent): void {
    const files = [...(event.clipboardData?.files ?? [])].filter((file) =>
      file.type.startsWith('image/'),
    );
    if (files.length > 0 && !event.clipboardData?.getData('text/plain')) {
      event.preventDefault();
      this.screenshots()?.add(files);
    }
  }

  protected edit(words: TestWords): void {
    this.editing.set(false);
    void this.store.edit(this.taskId(), this.test().id, words);
  }

  protected remove(): void {
    this.typed = undefined;
    void this.store.remove(this.taskId(), this.test().id);
  }
}

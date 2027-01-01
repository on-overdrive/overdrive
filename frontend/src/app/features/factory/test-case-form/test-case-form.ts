import { Component, input, output } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { TestWords } from '../test-lists-store';

/** The words of a case the user adds or changes. */
@Component({
  selector: 'app-test-case-form',
  imports: [TranslatePipe],
  templateUrl: './test-case-form.html',
  styleUrl: './test-case-form.css',
})
export class TestCaseForm {
  readonly words = input<TestWords>({ action: '', expected: '' });
  readonly saved = output<TestWords>();
  readonly cancelled = output();

  protected save(event: Event, action: string, expected: string): void {
    event.preventDefault();
    if (action.trim() && expected.trim()) {
      this.saved.emit({ action: action.trim(), expected: expected.trim() });
    }
  }
}

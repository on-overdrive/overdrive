import { Component, DestroyRef, inject, input, output, signal } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** How long the button waits for the second press. */
const CONFIRMATION_MILLISECONDS = 4000;
/** A second press this soon is a double click, not an answer. */
const DOUBLE_CLICK_MILLISECONDS = 350;

/** Deletes on a second press: the first one opens its bin and asks to confirm. */
@Component({
  selector: 'app-delete-button',
  imports: [TranslatePipe],
  templateUrl: './delete-button.html',
  styleUrl: './delete-button.css',
})
export class DeleteButton {
  /** What it deletes, such as "Delete the stage"; translated here. */
  readonly label = input.required<string>();
  readonly disabled = input(false);
  readonly confirmed = output();

  /** Whether the next press deletes. */
  protected readonly armed = signal(false);
  private armedAt = 0;
  private timer?: ReturnType<typeof setTimeout>;

  constructor() {
    inject(DestroyRef).onDestroy(() => clearTimeout(this.timer));
  }

  protected press(): void {
    if (!this.armed()) {
      this.armed.set(true);
      this.armedAt = Date.now();
      this.timer = setTimeout(() => this.disarm(), CONFIRMATION_MILLISECONDS);
    } else if (Date.now() - this.armedAt >= DOUBLE_CLICK_MILLISECONDS) {
      this.disarm();
      this.confirmed.emit();
    }
  }

  protected disarm(): void {
    clearTimeout(this.timer);
    this.armed.set(false);
  }

  /** Escape gives up the deletion, and closes nothing else. */
  protected escape(event: Event): void {
    if (this.armed()) {
      event.stopPropagation();
      this.disarm();
    }
  }
}

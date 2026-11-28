import { Component, input, output } from '@angular/core';
import { IconButton } from './icon-button';
import { TranslatePipe } from './i18n/translate-pipe';

/**
 * A modal panel over a dimmed backdrop. Escape and a click on the backdrop
 * close it; the content and the footer are projected.
 */
@Component({
  selector: 'app-dialog-frame',
  imports: [TranslatePipe, IconButton],
  host: { '(document:keydown.escape)': 'closeOnEscape($event)' },
  template: `
    <div class="backdrop" (click)="closed.emit()"></div>
    <section
      class="panel"
      role="dialog"
      aria-modal="true"
      [attr.aria-label]="title() | t"
      [style.width.px]="width()"
    >
      <header>
        <h2>{{ title() | t }}</h2>
        <app-icon-button icon="close" label="Close" (pressed)="closed.emit()" />
      </header>
      <div class="content"><ng-content /></div>
      <footer><ng-content select="[dialog-footer]" /></footer>
    </section>
  `,
  styleUrl: './dialog-frame.css',
})
export class DialogFrame {
  readonly title = input.required<string>();
  readonly width = input(520);
  readonly closed = output<void>();

  /** Escape already handled, by a menu over the dialog, leaves it open. */
  protected closeOnEscape(event: Event): void {
    if (!event.defaultPrevented) {
      this.closed.emit();
    }
  }
}

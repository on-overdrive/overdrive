import { Component, input, output } from '@angular/core';
import type { Listener } from '@backend/features/ports';
import { IconButton } from '@shared/icon-button/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** One listening port: its process and the button that stops it. */
@Component({
  selector: 'app-listener-row',
  imports: [IconButton, TranslatePipe],
  templateUrl: './listener-row.html',
  styleUrl: './listener-row.css',
})
export class ListenerRow {
  readonly listener = input.required<Listener>();
  readonly busy = input(false);
  readonly stopped = output<void>();
}

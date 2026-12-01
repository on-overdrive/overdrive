import { Component, input, output } from '@angular/core';
import type { Listener } from '@backend/features/ports';
import { IconButton } from '@shared/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** One listening port: its process and the button that stops it. */
@Component({
  selector: 'app-listener-row',
  imports: [IconButton, TranslatePipe],
  template: `
    <span class="port monospace">{{ listener().port }}</span>
    <div class="text">
      <strong>{{ listener().processName || ('Unknown process' | t) }}</strong>
      <span class="monospace">
        {{ 'PID {id}' | t: { id: listener().processId } }} · {{ listener().address }}
      </span>
    </div>
    @if (listener().own) {
      <span class="own">overdrive</span>
    } @else {
      <app-icon-button
        icon="stop"
        label="Stop this process"
        tone="danger"
        [disabled]="busy()"
        (pressed)="stopped.emit()"
      />
    }
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-5);
      padding: var(--space-3) 0;
      border-bottom: 1px solid var(--color-border);
    }
    .port {
      flex: none;
      width: 64px;
      color: var(--color-text-strong);
      font-weight: 600;
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-width: 0;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
    strong {
      overflow: hidden;
      color: var(--color-text-strong);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .own {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
  `,
})
export class ListenerRow {
  readonly listener = input.required<Listener>();
  readonly busy = input(false);
  readonly stopped = output<void>();
}

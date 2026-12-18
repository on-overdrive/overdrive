import { Component, input } from '@angular/core';
import { TranslatePipe } from './i18n/translate-pipe';

/** Centered spinner shown while an area reads what it shows. */
@Component({
  selector: 'app-loading-indicator',
  imports: [TranslatePipe],
  host: { role: 'status' },
  template: `
    <span class="spinner"></span>
    <span class="label">{{ label() | t }}</span>
  `,
  styles: `
    :host {
      display: flex;
      flex: 1;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      gap: var(--space-4);
      padding: var(--space-7);
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
      /* A quick answer shows no spinner at all, rather than a flash of one. */
      animation: appear var(--duration-medium, 200ms) ease-out 150ms backwards;
    }
    .spinner {
      width: 20px;
      height: 20px;
      border: 2px solid var(--color-border-strong);
      border-top-color: var(--color-info);
      border-radius: 50%;
      animation: spin 0.8s linear infinite;
    }
    @keyframes spin {
      to {
        transform: rotate(360deg);
      }
    }
    @keyframes appear {
      from {
        opacity: 0;
      }
    }
  `,
})
export class LoadingIndicator {
  readonly label = input('Loading…');
}

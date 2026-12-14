import { Component, input, model } from '@angular/core';
import { Icon, type IconName } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** A service the welcome can connect. */
export interface ServiceChoice<Identifier extends string> {
  identifier: Identifier;
  icon: IconName;
  title: string;
  summary: string;
  /** Whether its connection is saved already. */
  connected: boolean;
}

/** Offers the services side by side, so only the form of the chosen one shows. */
@Component({
  selector: 'app-service-picker',
  imports: [TranslatePipe, Icon],
  template: `
    @for (service of services(); track service.identifier) {
      <button
        type="button"
        [attr.aria-pressed]="service.identifier === chosen()"
        (click)="chosen.set(service.identifier)"
      >
        <span class="heading">
          <app-icon [name]="service.icon" [size]="20" />
          <span class="title">{{ service.title }}</span>
          @if (service.connected) {
            <span class="connected">
              <app-icon name="passed" [size]="14" /> {{ 'Connected' | t }}
            </span>
          }
        </span>
        <span class="summary">{{ service.summary | t }}</span>
      </button>
    }
  `,
  styles: `
    :host {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
      gap: var(--space-5);
    }
    button {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
      padding: var(--space-5) var(--space-6);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
      text-align: left;
      cursor: pointer;
    }
    button:hover {
      border-color: var(--color-border-strong);
    }
    button[aria-pressed='true'] {
      border-color: var(--color-accent);
      background: var(--color-accent-soft);
    }
    .heading {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      color: var(--color-text-strong);
    }
    .title {
      flex: 1;
      font-size: var(--text-md);
      font-weight: 600;
    }
    .connected {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      color: var(--color-success);
      font-size: var(--text-xs);
    }
    .summary {
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
  `,
})
export class ServicePicker<Identifier extends string> {
  readonly services = input.required<ServiceChoice<Identifier>[]>();
  /** The service picked; none at first. */
  readonly chosen = model<Identifier | undefined>();
}

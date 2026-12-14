import { Component, inject, input, model, type OnInit } from '@angular/core';
import { ConnectionsStore, type ConnectedService } from '@core/integrations/connections-store';
import { Icon, type IconName } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** A service with a tab of its own. */
export interface ServiceTab<Service extends ConnectedService> {
  identifier: Service;
  icon: IconName;
  title: string;
}

/** The services of a page, one tab each; a green dot marks those connected. */
@Component({
  selector: 'app-service-tabs',
  imports: [Icon, TranslatePipe],
  host: { role: 'tablist' },
  template: `
    @for (service of services(); track service.identifier) {
      <button
        type="button"
        role="tab"
        [attr.aria-selected]="service.identifier === chosen()"
        (click)="chosen.set(service.identifier)"
      >
        <app-icon [name]="service.icon" [size]="16" />
        <span class="name">{{ service.title }}</span>
        @if (connections.connected().has(service.identifier)) {
          <span
            class="dot"
            role="img"
            [title]="'Connected' | t"
            [attr.aria-label]="'Connected' | t"
          ></span>
        }
      </button>
    }
  `,
  styles: `
    :host {
      display: flex;
      gap: var(--space-2);
      border-bottom: 1px solid var(--color-border);
    }
    button {
      display: inline-flex;
      align-items: center;
      gap: var(--space-3);
      margin-bottom: -1px;
      padding: var(--space-4) var(--space-5);
      border: none;
      border-bottom: 2px solid transparent;
      background: none;
      color: var(--color-text-muted);
      cursor: pointer;
    }
    button:hover {
      color: var(--color-text-strong);
    }
    button[aria-selected='true'] {
      border-bottom-color: var(--color-accent);
      color: var(--color-text-strong);
      font-weight: 500;
    }
    .dot {
      width: 7px;
      height: 7px;
      border-radius: 50%;
      background: var(--color-success);
    }
  `,
})
export class ServiceTabs<Service extends ConnectedService> implements OnInit {
  readonly services = input.required<ServiceTab<Service>[]>();
  readonly chosen = model<Service | undefined>();
  protected readonly connections = inject(ConnectionsStore);

  /**
   * Opens on the first service connected. It is settled once: a test ending
   * later must not change the form the user is filling.
   */
  ngOnInit(): void {
    const services = this.services();
    const connected = this.connections.connected();
    this.chosen.set(
      (services.find((service) => connected.has(service.identifier)) ?? services[0])?.identifier,
    );
  }
}

import { Component, inject, input, model, type OnInit } from '@angular/core';
import { ConnectionsStore, type ConnectedService } from '@core/integrations/connections-store';
import { Icon, type IconName } from '@shared/icon/icon';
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
  templateUrl: './service-tabs.html',
  styleUrl: './service-tabs.css',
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

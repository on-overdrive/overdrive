import { Component, input, model } from '@angular/core';
import { Icon, type IconName } from '@shared/icon/icon';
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
  templateUrl: './service-picker.html',
  styleUrl: './service-picker.css',
})
export class ServicePicker<Identifier extends string> {
  readonly services = input.required<ServiceChoice<Identifier>[]>();
  /** The service picked; none at first. */
  readonly chosen = model<Identifier | undefined>();
}

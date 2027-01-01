import { Component, inject } from '@angular/core';
import { PluginInterfaceStore } from '@core/plugins/plugin-interface-store';
import { Icon } from '@shared/icon/icon';

/** The status bar items the enabled plugins add. */
@Component({
  selector: 'app-plugin-status-items',
  imports: [Icon],
  templateUrl: './plugin-status-items.html',
  styleUrl: './plugin-status-items.css',
})
export class PluginStatusItems {
  protected readonly plugins = inject(PluginInterfaceStore);
}

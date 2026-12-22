import { Injectable } from '@angular/core';
import { HiddenItemsStore } from '@core/workspace/hidden-items-store';

const HIDDEN_STORAGE_KEY = 'overdrive.status-bar.hidden';

/** The items of the status bar the user can hide, from left to right. */
export const STATUS_BAR_ITEMS = [
  { identifier: 'task', label: 'Task' },
  { identifier: 'branch', label: 'Branch' },
  { identifier: 'scripts', label: 'Scripts' },
  { identifier: 'tunnels', label: 'SSH tunnels' },
  { identifier: 'plugins', label: 'Plugins' },
  { identifier: 'ports', label: 'Ports' },
  { identifier: 'usage', label: 'Plan usage' },
  { identifier: 'attention', label: 'Tasks that need you' },
  { identifier: 'remoteControl', label: 'Remote control' },
  { identifier: 'notifications', label: 'Notifications' },
  { identifier: 'stayAwake', label: 'Stay awake' },
] as const;

export type StatusBarItem = (typeof STATUS_BAR_ITEMS)[number]['identifier'];

/** Which items of the status bar the user hid, kept on this computer. */
@Injectable({ providedIn: 'root' })
export class StatusBarItemsStore extends HiddenItemsStore<StatusBarItem> {
  constructor() {
    super(
      HIDDEN_STORAGE_KEY,
      STATUS_BAR_ITEMS.map((item) => item.identifier),
    );
  }
}

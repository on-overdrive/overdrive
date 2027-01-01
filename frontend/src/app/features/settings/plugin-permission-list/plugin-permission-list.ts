import { Component, inject, input, output } from '@angular/core';
import { Access, Risk, type PermissionState } from '@backend/features/plugins';
import { describePermission } from '@core/plugins/permission-descriptions';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';

/** A permission the user changed, with its new access. */
export interface PermissionChange {
  permission: PermissionState['name'];
  access: Access;
}

/**
 * The permissions a plugin needs, each with what it lets the plugin do, how
 * risky it is and what the user decided: allowed, asked each time or denied.
 */
@Component({
  selector: 'app-plugin-permission-list',
  imports: [TranslatePipe, SelectMenu],
  templateUrl: './plugin-permission-list.html',
  styleUrl: './plugin-permission-list.css',
})
export class PluginPermissionList {
  readonly permissions = input.required<PermissionState[]>();
  readonly disabled = input(false);
  readonly changed = output<PermissionChange>();
  protected readonly low = Risk.RiskLow;
  protected readonly high = Risk.RiskHigh;
  protected readonly unreviewed = Access.$zero;
  protected readonly describe = describePermission;
  private readonly i18n = inject(I18nStore);

  protected optionsFor(permission: PermissionState): SelectMenuOption<Access>[] {
    return [
      ...(permission.reviewed
        ? []
        : [{ value: Access.$zero, label: this.i18n.t('Not reviewed'), disabled: true }]),
      { value: Access.AccessAllow, label: this.i18n.t('Allow') },
      ...(permission.askable
        ? [{ value: Access.AccessAsk, label: this.i18n.t('Ask each time') }]
        : []),
      { value: Access.AccessDeny, label: this.i18n.t('Deny') },
    ];
  }

  protected choose(permission: PermissionState, access: Access): void {
    if (access !== Access.$zero && (!permission.reviewed || access !== permission.access)) {
      this.changed.emit({ permission: permission.name, access });
    }
  }
}

import { Component, inject, input, output } from '@angular/core';
import { Access, Risk, type PermissionState } from '@backend/features/plugins';
import { describePermission } from '@core/plugins/permission-descriptions';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';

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
  template: `
    @for (permission of permissions(); track permission.name) {
      @let description = describe(permission.name);
      <div class="permission" [class.unreviewed]="!permission.reviewed">
        <div class="text">
          <span class="title">
            {{ description.title | t: description.parameters }}
            @if (permission.risk !== low) {
              <span class="risk" [class.high]="permission.risk === high">{{
                (permission.risk === high ? 'High risk' : 'Medium risk') | t
              }}</span>
            }
            @if (!permission.reviewed) {
              <span class="new">{{ 'New' | t }}</span>
            }
          </span>
          <span class="description">{{ description.description | t: description.parameters }}</span>
        </div>
        <app-select-menu
          [label]="description.title | t: description.parameters"
          [options]="optionsFor(permission)"
          [value]="permission.reviewed ? permission.access : unreviewed"
          [disabled]="disabled()"
          (valueChange)="choose(permission, $event)"
        />
      </div>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
    }
    .permission {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      padding: var(--space-3) 0;
    }
    .permission + .permission {
      border-top: 1px solid var(--color-border);
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-1);
      min-width: 0;
    }
    .title {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: var(--space-2);
      color: var(--color-text-strong);
      font-size: var(--text-sm);
    }
    .description {
      color: var(--color-text-muted);
      font-size: var(--text-xs);
    }
    .risk,
    .new {
      padding: 0 var(--space-2);
      border-radius: var(--radius-sm);
      background: var(--color-surface);
      color: var(--color-warning);
      font-size: var(--text-xs);
    }
    .risk.high {
      color: var(--color-danger);
    }
    .new {
      color: var(--color-accent);
    }
    app-select-menu {
      flex: none;
      min-width: 140px;
    }
  `,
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

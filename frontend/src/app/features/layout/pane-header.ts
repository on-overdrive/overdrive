import { Component, input, output } from '@angular/core';
import { TerminalRole } from '@backend/domain';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';

const ROLE_LABELS: Record<string, string> = {
  [TerminalRole.TerminalRoleAgent]: 'Agent',
  [TerminalRole.TerminalRoleShell]: 'Shell',
  [TerminalRole.TerminalRoleSetup]: 'Setup',
};

/** The thin bar above a terminal pane: its role and split actions. */
@Component({
  selector: 'app-pane-header',
  imports: [Icon, IconButton],
  template: `
    <app-icon [name]="role() === 'agent' ? 'agent' : 'terminal'" [size]="13" />
    <span class="label">{{ roleLabel() }}</span>
    @if (detail()) {
      <span class="detail">{{ detail() }}</span>
    }
    <span class="spacer"></span>
    <app-icon-button
      icon="splitRight"
      label="Split right"
      [size]="13"
      (pressed)="splitRight.emit()"
    />
    <app-icon-button icon="splitDown" label="Split down" [size]="13" (pressed)="splitDown.emit()" />
    @if (closable()) {
      <app-icon-button icon="close" label="Close the pane" [size]="13" (pressed)="closed.emit()" />
    }
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      height: 28px;
      padding: 0 var(--space-2) 0 var(--space-4);
      border-bottom: 1px solid var(--color-border);
      background: var(--color-background);
      color: var(--color-text-muted);
      font-size: var(--text-xs);
    }
    :host-context(.focused) {
      color: var(--color-text-strong);
    }
    .label {
      font-weight: 600;
      text-transform: uppercase;
      letter-spacing: 0.05em;
    }
    .detail {
      color: var(--color-text-subtle);
    }
    .spacer {
      flex: 1;
    }
  `,
})
export class PaneHeader {
  readonly role = input.required<TerminalRole>();
  readonly detail = input('');
  readonly closable = input(true);
  readonly splitRight = output<void>();
  readonly splitDown = output<void>();
  readonly closed = output<void>();

  protected roleLabel(): string {
    return ROLE_LABELS[this.role()] ?? this.role();
  }
}

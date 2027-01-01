import { Component, input } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import type { TokenPermission } from '../connection';

/** What a token needs, for a page that cannot be opened with it chosen already. */
@Component({
  selector: 'app-token-permissions',
  imports: [TranslatePipe],
  templateUrl: './token-permissions.html',
  styleUrl: './token-permissions.css',
  host: { class: 'permissions' },
})
export class TokenPermissions {
  readonly permissions = input.required<readonly TokenPermission[]>();
  /** What else to choose on that page; empty for nothing. */
  readonly advice = input('');
}

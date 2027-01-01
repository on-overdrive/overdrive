import { Component, inject } from '@angular/core';
import { SandboxExitsStore } from '@core/workspace/sandbox-exits-store';
import { IconButton } from '@shared/icon-button/icon-button';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The commands that leave the sandbox without asking, each revocable. */
@Component({
  selector: 'app-sandbox-grant-list',
  imports: [TranslatePipe, IconButton],
  templateUrl: './sandbox-grant-list.html',
  styleUrls: ['../settings-card.css', './sandbox-grant-list.css'],
})
export class SandboxGrantList {
  protected readonly store = inject(SandboxExitsStore);
}

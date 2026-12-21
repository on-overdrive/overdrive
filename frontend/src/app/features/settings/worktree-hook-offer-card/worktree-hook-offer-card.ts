import { Component, inject } from '@angular/core';
import { WorktreeHookSetupStore } from '@features/worktree-hook-setup/worktree-hook-setup-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Whether a project just added is offered a worktree hook. */
@Component({
  selector: 'app-worktree-hook-offer-card',
  imports: [TranslatePipe],
  templateUrl: './worktree-hook-offer-card.html',
  styleUrl: '../settings-card.css',
})
export class WorktreeHookOfferCard {
  protected readonly store = inject(WorktreeHookSetupStore);
}

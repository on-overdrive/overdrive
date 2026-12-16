import { Component, inject } from '@angular/core';
import { WorktreeHookSetupStore } from '@features/worktree-hook-setup/worktree-hook-setup-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Whether a project just added is offered a worktree hook. */
@Component({
  selector: 'app-worktree-hook-offer-card',
  imports: [TranslatePipe],
  template: `
    <div class="card">
      <label class="row">
        <span class="row-text">
          <span class="row-label">{{ 'Offer a hook when a project is added' | t }}</span>
          <span class="row-hint">{{
            'Have the default agent write it, or copy the hook of another project.' | t
          }}</span>
        </span>
        <input
          type="checkbox"
          class="switch"
          [checked]="store.enabled()"
          (change)="store.setEnabled($any($event.target).checked)"
        />
      </label>
    </div>
  `,
  styleUrl: './settings-card.css',
})
export class WorktreeHookOfferCard {
  protected readonly store = inject(WorktreeHookSetupStore);
}

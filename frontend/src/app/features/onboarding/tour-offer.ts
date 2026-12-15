import { Component, inject } from '@angular/core';
import { Autofocus } from '@shared/autofocus';
import { DialogFrame } from '@shared/dialog-frame';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { TourStore } from './tour-store';

/** Offers the tour once the first setup is over. */
@Component({
  selector: 'app-tour-offer',
  imports: [Autofocus, DialogFrame, TranslatePipe],
  template: `
    <app-dialog-frame [title]="'Take a quick tour?'" [width]="440" (closed)="tour.close()">
      <p>
        {{
          'Five short steps show the basics: add a project, create a worktree, run the application, review the code and follow the pull requests.'
            | t
        }}
      </p>
      <p class="later">
        {{ 'You can start it at any time from the command palette.' | t }}
      </p>
      <ng-container dialog-footer>
        <button type="button" class="button" (click)="tour.close()">{{ 'Not now' | t }}</button>
        <button type="button" class="button primary" autofocus (click)="tour.start()">
          {{ 'Start the tour' | t }}
        </button>
      </ng-container>
    </app-dialog-frame>
  `,
  styles: `
    p {
      margin: 0;
      line-height: 1.5;
    }
    .later {
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
  `,
})
export class TourOffer {
  protected readonly tour = inject(TourStore);
}

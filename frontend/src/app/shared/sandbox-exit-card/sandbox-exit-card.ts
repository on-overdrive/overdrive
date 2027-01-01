import { Component, input, output } from '@angular/core';
import { Decision, type Exit } from '@backend/features/sandboxexits';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * A command an agent asks to run outside its sandbox, with why, and the
 * answers: deny, once, until the agent stops, for the project.
 */
@Component({
  selector: 'app-sandbox-exit-card',
  imports: [Icon, TranslatePipe],
  templateUrl: './sandbox-exit-card.html',
  styleUrl: './sandbox-exit-card.css',
  host: { role: 'group', '[attr.aria-label]': 'exit().command' },
})
export class SandboxExitCard {
  readonly exit = input.required<Exit>();
  readonly decided = output<Decision>();
  protected readonly decision = Decision;
}

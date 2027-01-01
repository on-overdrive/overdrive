import { Component, inject, input, signal } from '@angular/core';
import { type TokenSavings } from '@backend/features/tasks';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { TokenSavingsStore } from '../token-savings-store';

/** The MCP tools of Overdrive, each one turned on or off. */
@Component({
  selector: 'app-token-savings-tools-card',
  imports: [TranslatePipe, Icon],
  templateUrl: './token-savings-tools-card.html',
  styleUrls: ['../settings-card.css', './token-savings-tools-card.css'],
})
export class TokenSavingsToolsCard {
  readonly savings = input.required<TokenSavings>();
  protected readonly store = inject(TokenSavingsStore);
  protected readonly expanded = signal(false);

  protected leftOut(): string[] {
    return this.savings().leftOutOverdriveTools ?? [];
  }

  protected toggle(name: string, offered: boolean): void {
    const others = this.leftOut().filter((leftOutName) => leftOutName !== name);
    void this.store.change({ leftOutOverdriveTools: offered ? others : [...others, name] });
  }
}

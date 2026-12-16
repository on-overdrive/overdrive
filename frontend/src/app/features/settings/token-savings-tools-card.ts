import { Component, inject, input } from '@angular/core';
import { type TokenSavings } from '@backend/features/tasks';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { TokenSavingsStore } from './token-savings-store';

/** The MCP tools of Overdrive, each one turned on or off. */
@Component({
  selector: 'app-token-savings-tools-card',
  imports: [TranslatePipe],
  template: `
    <h3 class="card-title">{{ 'Overdrive tools' | t }}</h3>
    <div class="card">
      <div class="row">
        <span class="row-hint">{{
          'Turn off the tools your agents do not need: each one costs tokens in every message. Agents started earlier keep theirs until they start again.'
            | t
        }}</span>
      </div>
      @for (tool of store.tools(); track tool.name) {
        <label class="row">
          <span class="row-text">
            <span class="row-label"
              ><code>{{ tool.name }}</code></span
            >
            <span class="row-hint">{{ tool.description }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [checked]="!leftOut().includes(tool.name)"
            (change)="toggle(tool.name, $any($event.target).checked)"
          />
        </label>
      }
    </div>
  `,
  styleUrls: ['./settings-card.css'],
  styles: `
    :host {
      display: block;
    }
  `,
})
export class TokenSavingsToolsCard {
  readonly savings = input.required<TokenSavings>();
  protected readonly store = inject(TokenSavingsStore);

  protected leftOut(): string[] {
    return this.savings().leftOutOverdriveTools ?? [];
  }

  protected toggle(name: string, offered: boolean): void {
    const others = this.leftOut().filter((leftOutName) => leftOutName !== name);
    void this.store.change({ leftOutOverdriveTools: offered ? others : [...others, name] });
  }
}

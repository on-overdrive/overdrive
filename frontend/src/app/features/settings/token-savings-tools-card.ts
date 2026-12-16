import { Component, inject, input, signal } from '@angular/core';
import { type TokenSavings } from '@backend/features/tasks';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { TokenSavingsStore } from './token-savings-store';

/** The MCP tools of Overdrive, each one turned on or off. */
@Component({
  selector: 'app-token-savings-tools-card',
  imports: [TranslatePipe, Icon],
  template: `
    <h3 class="card-title">{{ 'Overdrive tools' | t }}</h3>
    <div class="card">
      <button
        type="button"
        class="row unfold"
        [attr.aria-expanded]="expanded()"
        (click)="expanded.set(!expanded())"
      >
        <span class="row-text">
          <span class="row-label">{{
            '{offered} of {total} tools on'
              | t: { offered: store.tools().length - leftOut().length, total: store.tools().length }
          }}</span>
          <span class="row-hint">{{
            'Turn off the tools your agents do not need: each one costs tokens in every message. Agents started earlier keep theirs until they start again.'
              | t
          }}</span>
        </span>
        <app-icon [name]="expanded() ? 'chevronDown' : 'chevronRight'" [size]="12" />
      </button>
      @if (expanded()) {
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
      }
    </div>
  `,
  styleUrls: ['./settings-card.css'],
  styles: `
    :host {
      display: block;
    }

    .unfold {
      width: 100%;
      border: none;
      background: none;
      color: inherit;
      font: inherit;
      text-align: start;
      cursor: pointer;
    }
  `,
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

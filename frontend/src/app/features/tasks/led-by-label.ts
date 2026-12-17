import { Component, computed, inject, input } from '@angular/core';
import type { Task } from '@backend/domain';
import { TeamsStore } from '@core/workspace/teams-store';
import { I18nStore } from '@shared/i18n/i18n-store';

/**
 * Marks, on the title line of a card, a task another one leads: an outline
 * where the lead has a filled badge. A click goes to the lead.
 */
@Component({
  selector: 'app-led-by-label',
  host: {
    role: 'link',
    '[attr.title]': 'title()',
    '(click)': 'teams.goTo($event, lead())',
  },
  template: `{{ label() }}`,
  styles: `
    :host {
      flex: 0 1 auto;
      min-width: 3em;
      max-width: 55%;
      height: 16px;
      padding: 0 5px;
      overflow: hidden;
      border: 1px solid color-mix(in srgb, var(--color-accent) 55%, transparent);
      border-radius: 8px;
      color: var(--color-accent);
      font-size: var(--text-xs);
      font-weight: 600;
      line-height: 14px;
      text-overflow: ellipsis;
      white-space: nowrap;
      cursor: pointer;
    }
    :host(:hover) {
      background: var(--color-accent-soft);
    }
  `,
})
export class LedByLabel {
  readonly lead = input.required<Task>();
  /** The task that is led, to name its lead the shortest way. */
  readonly task = input.required<Task>();
  protected readonly teams = inject(TeamsStore);
  private readonly i18n = inject(I18nStore);
  protected readonly label = computed(() =>
    this.i18n.t('Led by {name}', { name: this.teams.nameFrom(this.lead(), this.task()) }),
  );
  protected readonly title = computed(() =>
    this.i18n.t('Led by {name}', { name: this.teams.nameOf(this.lead()) }),
  );
}

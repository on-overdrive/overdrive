import { Component, computed, inject, input } from '@angular/core';
import type { Task } from '@backend/domain';
import { TeamsStore } from '@core/workspace/teams-store';
import { I18nStore } from '@shared/i18n/i18n-store';

/**
 * Marks, on the title line of a card, a workspace whose agent leads other
 * tasks, with their number. A click goes to them.
 */
@Component({
  selector: 'app-team-lead-badge',
  host: {
    '[attr.title]': 'title()',
    '[attr.aria-label]': 'title()',
    role: 'link',
    '(click)': 'open($event)',
  },
  template: `{{ label() }}`,
  styles: `
    :host {
      display: inline-flex;
      flex: none;
      align-items: center;
      height: 16px;
      padding: 0 5px;
      border-radius: 8px;
      background: var(--color-accent-soft);
      color: var(--color-accent);
      font-size: var(--text-xs);
      font-weight: 600;
      line-height: 1;
      cursor: pointer;
    }
    :host(:hover) {
      background: color-mix(in srgb, var(--color-accent) 25%, transparent);
    }
  `,
})
export class TeamLeadBadge {
  readonly task = input.required<Task>();
  readonly members = input.required<Task[]>();
  private readonly teams = inject(TeamsStore);
  private readonly i18n = inject(I18nStore);
  protected readonly label = computed(() =>
    this.i18n.t('Leading {count}', { count: this.members().length }),
  );
  protected readonly title = computed(() =>
    this.i18n.t('Leads {names}', {
      names: this.members()
        .map((member) => this.teams.nameOf(member))
        .join(', '),
    }),
  );

  protected open(event: MouseEvent): void {
    this.teams.openMembers(event, this.members());
  }
}

import { Component, computed, inject, input, output } from '@angular/core';
import type { StaleBranch } from '@backend/features/sourcecontrol';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';
import { timeSince } from '@shared/time-since';
import { branchLabel, riskOf } from './stale-branches';

/** A branch offered for deletion: its box, what it holds, and a way to always keep it. */
@Component({
  selector: 'li[appStaleBranchRow]',
  imports: [TranslatePipe, Icon],
  host: { '[class.selected]': 'selected()' },
  template: `
    <label>
      <input
        type="checkbox"
        [checked]="selected()"
        [disabled]="disabled()"
        (change)="toggled.emit($any($event.target).checked)"
      />
      <span class="text">
        <span class="line">
          <span class="name monospace" [title]="label()">{{ branch().name }}</span>
          <span class="chip">{{ branch().remote || ('local' | t) }}</span>
          @switch (risk()) {
            @case ('merged') {
              <span class="badge merged">
                <app-icon name="merged" [size]="11" /> {{ 'Merged' | t }}
              </span>
            }
            @case ('keptElsewhere') {
              <span
                class="badge"
                [title]="'Not merged, but its commits are on another branch' | t"
                >{{ 'Copy elsewhere' | t }}</span
              >
            }
            @case ('onlyCopy') {
              <span
                class="badge risky"
                [title]="'Not merged, and no other branch has its commits' | t"
              >
                <app-icon name="warning" [size]="11" /> {{ 'Only copy' | t }}
              </span>
            }
          }
        </span>
        <span class="details">
          @if (branch().subject) {
            <span class="subject">{{ branch().subject }}</span> ·
          }
          {{ branch().author }} · {{ since() }}
        </span>
      </span>
    </label>
    <button
      type="button"
      class="keep"
      [title]="'Always keep {branch}' | t: { branch: branch().name }"
      [disabled]="disabled()"
      (click)="kept.emit()"
    >
      <app-icon name="pin" [size]="12" /> {{ 'Keep' | t }}
    </button>
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      padding-right: var(--space-3);
      border-radius: var(--radius-md);
    }
    :host(:hover),
    :host(:focus-within) {
      background: var(--color-hover);
    }
    :host(.selected) {
      background: var(--color-selection);
    }
    label {
      display: flex;
      flex: 1;
      align-items: flex-start;
      gap: var(--space-4);
      min-width: 0;
      padding: var(--space-3) var(--space-4);
      cursor: pointer;
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-1);
      min-width: 0;
    }
    .line {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
    }
    .name {
      overflow: hidden;
      white-space: nowrap;
      text-overflow: ellipsis;
    }
    .chip,
    .badge {
      display: inline-flex;
      flex: none;
      align-items: center;
      gap: var(--space-1);
      padding: 0 var(--space-2);
      border-radius: var(--radius-sm);
      background: var(--color-hover);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .badge.merged {
      color: var(--color-success);
    }
    .badge.risky {
      color: var(--color-warning);
    }
    .details {
      overflow: hidden;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      white-space: nowrap;
      text-overflow: ellipsis;
    }
    .subject {
      color: var(--color-text);
    }
    .keep {
      display: inline-flex;
      flex: none;
      align-items: center;
      gap: var(--space-1);
      padding: var(--space-1) var(--space-3);
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      cursor: pointer;
      opacity: 0;
    }
    :host(:hover) .keep,
    :host(:focus-within) .keep {
      opacity: 1;
    }
    .keep:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
  `,
})
export class StaleBranchRow {
  readonly branch = input.required<StaleBranch>();
  readonly selected = input(false);
  readonly disabled = input(false);
  /** The box was ticked or unticked. */
  readonly toggled = output<boolean>();
  /** The branch is never to be offered again. */
  readonly kept = output();

  private readonly i18n = inject(I18nStore);
  protected readonly label = computed(() => branchLabel(this.branch()));
  protected readonly risk = computed(() => riskOf(this.branch()));
  protected readonly since = computed(() =>
    timeSince(this.branch().lastCommitAt, this.i18n.language()),
  );
}

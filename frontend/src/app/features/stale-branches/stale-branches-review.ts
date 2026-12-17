import { Component, input, model } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';
import { branchLabel, type DeletionSummary, type ProjectBranch } from './stale-branches';

/**
 * What deleting the chosen branches means, before they go: the safe ones,
 * those on a remote, and those whose commits nothing else holds, which the
 * user acknowledges.
 */
@Component({
  selector: 'app-stale-branches-review',
  imports: [TranslatePipe, Icon],
  template: `
    <p class="hint">{{ 'Before deleting {count} branches:' | t: { count: count() } }}</p>
    <ul class="consequences">
      @if (summary().merged > 0) {
        <li class="safe">
          <app-icon name="check" [size]="14" />
          {{ '{count} merged: nothing is lost.' | t: { count: summary().merged } }}
        </li>
      }
      @if (summary().keptElsewhere > 0) {
        <li class="safe">
          <app-icon name="check" [size]="14" />
          {{
            '{count} not merged, but their commits stay on another branch.'
              | t: { count: summary().keptElsewhere }
          }}
        </li>
      }
      @if (summary().remote.length > 0) {
        <li class="caution">
          <app-icon name="warning" [size]="14" />
          <span>
            {{
              '{count} on a remote: they disappear for everyone working on the repository.'
                | t: { count: summary().remote.length }
            }}
            <span class="names monospace">{{ names(summary().remote) }}</span>
          </span>
        </li>
      }
      @if (summary().onlyCopy.length > 0) {
        <li class="risky">
          <app-icon name="warning" [size]="14" />
          <span>
            {{
              '{count} hold the only copy of their commits: they are lost unless you undo.'
                | t: { count: summary().onlyCopy.length }
            }}
            <span class="names monospace">{{ names(summary().onlyCopy) }}</span>
          </span>
        </li>
      }
    </ul>
    <p class="hint">
      {{
        'Overdrive notes the last commit of each branch: Undo, in the message after deleting or in the settings, creates them again.'
          | t
      }}
    </p>
    @if (summary().onlyCopy.length > 0) {
      <label class="acknowledge">
        <input
          type="checkbox"
          [checked]="acknowledged()"
          (change)="acknowledged.set($any($event.target).checked)"
        />
        {{ 'I understand that commits found nowhere else will be deleted' | t }}
      </label>
    }
  `,
  styles: `
    :host {
      display: block;
    }
    .hint {
      margin: 0 0 var(--space-4);
      color: var(--color-text-subtle);
    }
    .consequences {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
      margin: 0 0 var(--space-5);
      padding: 0;
      list-style: none;
    }
    .consequences li {
      display: flex;
      align-items: flex-start;
      gap: var(--space-3);
      padding: var(--space-3) var(--space-4);
      border-radius: var(--radius-md);
      background: var(--color-surface);
    }
    .safe app-icon {
      color: var(--color-success);
    }
    .caution app-icon,
    .risky app-icon {
      color: var(--color-warning);
    }
    .names {
      display: block;
      margin-top: var(--space-1);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .acknowledge {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      margin-top: var(--space-4);
      cursor: pointer;
    }
  `,
})
export class StaleBranchesReview {
  readonly summary = input.required<DeletionSummary>();
  /** How many branches go. */
  readonly count = input.required<number>();
  /** Whether the user accepts to lose the commits found nowhere else. */
  readonly acknowledged = model(false);

  protected names(branches: ProjectBranch[]): string {
    return branches.map(({ branch }) => branchLabel(branch)).join(', ');
  }
}

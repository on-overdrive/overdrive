import { Component, computed, inject, signal } from '@angular/core';
import { Icon } from '@shared/icon';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { StaleBranchesStore } from '@features/stale-branches/stale-branches-store';
import { ALWAYS_KEPT_BRANCHES } from '@features/stale-branches/stale-branches';

/** The durations offered, each a number of days. */
const DAY_OPTIONS: SegmentOption<string>[] = [
  { value: '14', label: '2 weeks' },
  { value: '30', label: '1 month' },
  { value: '60', label: '2 months' },
  { value: '90', label: '3 months' },
  { value: '180', label: '6 months' },
];

/** Turns on the detection of stale branches and sets how old they are. */
@Component({
  selector: 'app-stale-branches-settings-card',
  imports: [TranslatePipe, SegmentedControl, Icon],
  template: `
    <section>
      <h3 class="card-title">{{ 'Stale branches' | t }}</h3>
      <div class="card">
        <label class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Detect stale branches' | t }}</span>
            <span class="row-hint">{{
              'Offers to delete the local and remote branches without a recent commit. Main, master, develop and the base branch are never offered.'
                | t
            }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [checked]="store.enabled()"
            (change)="store.setEnabled($any($event.target).checked)"
          />
        </label>
        @if (store.enabled()) {
          <div class="row">
            <span class="row-text">
              <span class="row-label">{{ 'Without a commit for' | t }}</span>
              <span class="row-hint">{{ 'Days since the last commit of the branch.' | t }}</span>
            </span>
            <app-segmented-control
              [options]="dayOptions"
              [value]="days()"
              (valueChange)="store.setDays(+$event)"
            />
          </div>
          <div class="row column">
            <span class="row-text">
              <span class="row-label">{{ 'Never delete' | t }}</span>
              <span class="row-hint">{{
                'Branches matching these names are never offered, nor deleted. A star stands for any characters: release/* keeps release/2.0.'
                  | t
              }}</span>
            </span>
            <div class="patterns">
              @for (branch of alwaysKept; track branch) {
                <span class="pattern locked" [title]="'Always kept' | t">
                  <app-icon name="pin" [size]="11" /> {{ branch }}
                </span>
              }
              <span class="pattern locked" [title]="'Always kept' | t">
                <app-icon name="pin" [size]="11" /> {{ 'base branch' | t }}
              </span>
              @for (pattern of store.kept(); track pattern) {
                <span class="pattern">
                  {{ pattern }}
                  <button
                    type="button"
                    [attr.aria-label]="'Stop keeping {pattern}' | t: { pattern: pattern }"
                    (click)="store.removeKept(pattern)"
                  >
                    <app-icon name="close" [size]="11" />
                  </button>
                </span>
              }
            </div>
            <form class="add" (submit)="$event.preventDefault(); add()">
              <input
                class="text-input monospace"
                autocomplete="off"
                spellcheck="false"
                placeholder="feature/keep-*"
                [attr.aria-label]="'Branch or pattern to keep' | t"
                [value]="typed()"
                (input)="typed.set($any($event.target).value)"
              />
              <button type="submit" class="button small" [disabled]="!typed().trim()">
                {{ 'Keep' | t }}
              </button>
              <span class="spacer"></span>
              <button type="button" class="button small" (click)="store.resetKept()">
                {{ 'Restore the defaults' | t }}
              </button>
            </form>
          </div>
          <div class="row">
            <span class="row-text">
              <span class="row-label">{{
                '{count} stale branches' | t: { count: store.count() }
              }}</span>
              @if (store.deleted().length > 0) {
                <span class="row-hint">{{
                  '{count} deleted since launch can still be restored.'
                    | t: { count: store.deleted().length }
                }}</span>
              }
            </span>
            @if (store.deleted().length > 0) {
              <button type="button" class="button small" (click)="store.restore(store.deleted())">
                {{ 'Restore them' | t }}
              </button>
            }
            <button
              type="button"
              class="button small"
              [disabled]="store.count() === 0"
              (click)="store.show()"
            >
              {{ 'Review' | t }}
            </button>
          </div>
        }
      </div>
    </section>
  `,
  styleUrl: './settings-card.css',
  styles: `
    .row.column {
      flex-direction: column;
      align-items: stretch;
      gap: var(--space-4);
    }
    .patterns {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-2);
    }
    .pattern {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      padding: var(--space-1) var(--space-3);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-sm);
      font-family: var(--font-mono);
      font-size: var(--text-xs);
    }
    .pattern.locked {
      color: var(--color-text-muted);
    }
    .pattern button {
      display: inline-flex;
      padding: 0;
      border: none;
      background: none;
      color: var(--color-text-muted);
      cursor: pointer;
    }
    .pattern button:hover {
      color: var(--color-text-strong);
    }
    .add {
      display: flex;
      align-items: center;
      gap: var(--space-3);
    }
    .add input {
      width: 220px;
    }
    .spacer {
      flex: 1;
    }
  `,
})
export class StaleBranchesSettingsCard {
  protected readonly store = inject(StaleBranchesStore);
  protected readonly dayOptions = DAY_OPTIONS;
  protected readonly days = computed(() => String(this.store.days()));
  protected readonly alwaysKept = ALWAYS_KEPT_BRANCHES;
  protected readonly typed = signal('');

  protected add(): void {
    this.store.addKept(this.typed());
    this.typed.set('');
  }
}

import { Component, computed, inject, signal } from '@angular/core';
import type { StaleBranch } from '@backend/features/sourcecontrol';
import { ProjectsStore } from '@core/workspace/projects-store';
import { DialogFrame } from '@shared/dialog-frame';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';
import { ProjectAvatar } from '@shared/project-avatar';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';
import { timeSince } from '@shared/time-since';
import {
  branchKey,
  branchLabel,
  filterBranches,
  needsReview,
  NO_FILTER,
  riskOf,
  summarize,
  type BranchFilter,
  type ProjectBranch,
} from './stale-branches';
import { StaleBranchesStore } from './stale-branches-store';

const STATUS_OPTIONS: SegmentOption<BranchFilter['status']>[] = [
  { value: 'all', label: 'All' },
  { value: 'merged', label: 'Merged' },
  { value: 'unmerged', label: 'Not merged' },
];

const LOCATION_OPTIONS: SegmentOption<BranchFilter['location']>[] = [
  { value: 'all', label: 'All' },
  { value: 'local', label: 'Local' },
  { value: 'remote', label: 'Remote' },
];

/**
 * Helps clean up the branches without a commit for a while. Only merged
 * branches are ticked at first; any other selection goes through a review
 * that says what would be lost, and a deletion can be undone right after.
 */
@Component({
  selector: 'app-stale-branches-dialog',
  imports: [TranslatePipe, DialogFrame, Icon, ProjectAvatar, SegmentedControl, SelectMenu],
  template: `
    @if (store.count() > 0 || step() === 'review') {
      <app-dialog-frame title="Clean up old branches" [width]="720" (closed)="close()">
        @if (step() === 'choose') {
          <p class="hint">
            {{
              '{count} branches have had no commit for {days} days. Merged ones are ticked: deleting them loses nothing, and every deletion can be undone right after.'
                | t: { count: store.count(), days: store.days() }
            }}
          </p>
          <div class="toolbar">
            <label class="search">
              <app-icon name="search" [size]="14" />
              <input
                type="search"
                class="text-input"
                autocomplete="off"
                spellcheck="false"
                [placeholder]="'Filter by name, message or author' | t"
                [value]="filter().query"
                (input)="setFilter({ query: $any($event.target).value })"
              />
            </label>
            <app-segmented-control
              [options]="statusOptions"
              [value]="filter().status"
              (valueChange)="setFilter({ status: $event })"
            />
            <app-segmented-control
              [options]="locationOptions"
              [value]="filter().location"
              (valueChange)="setFilter({ location: $event })"
            />
            @if (projectOptions().length > 2) {
              <app-select-menu
                [options]="projectOptions()"
                [value]="filter().projectId"
                (valueChange)="setFilter({ projectId: $event })"
              />
            }
          </div>
          <div class="list">
            @for (project of shown(); track project.projectId) {
              <section>
                <label class="project">
                  <input
                    type="checkbox"
                    [checked]="allSelected(project.projectId, project.branches)"
                    [indeterminate]="someSelected(project.projectId, project.branches)"
                    [disabled]="store.deleting()"
                    (change)="
                      selectAll(project.projectId, project.branches, $any($event.target).checked)
                    "
                  />
                  @if (projects.find(project.projectId); as found) {
                    <app-project-avatar
                      [name]="found.name"
                      [color]="found.avatarColor"
                      [letter]="found.avatarLetter"
                      [size]="18"
                    />
                    <span>{{ found.name }}</span>
                  }
                  <span class="count">{{ project.branches.length }}</span>
                </label>
                <ul>
                  @for (branch of project.branches; track label(branch)) {
                    <li [class.selected]="isSelected(project.projectId, branch)">
                      <label>
                        <input
                          type="checkbox"
                          [checked]="isSelected(project.projectId, branch)"
                          [disabled]="store.deleting()"
                          (change)="toggle(project.projectId, branch, $any($event.target).checked)"
                        />
                        <span class="text">
                          <span class="line">
                            <span class="name monospace" [title]="label(branch)">{{
                              branch.name
                            }}</span>
                            <span class="chip">{{ branch.remote || ('local' | t) }}</span>
                            @switch (risk(branch)) {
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
                            @if (branch.subject) {
                              <span class="subject">{{ branch.subject }}</span> ·
                            }
                            {{ branch.author }} · {{ since(branch) }}
                          </span>
                        </span>
                      </label>
                      <button
                        type="button"
                        class="keep"
                        [title]="'Always keep {branch}' | t: { branch: branch.name }"
                        [disabled]="store.deleting()"
                        (click)="store.keep(project.projectId, branch)"
                      >
                        <app-icon name="pin" [size]="12" /> {{ 'Keep' | t }}
                      </button>
                    </li>
                  }
                </ul>
              </section>
            } @empty {
              <div class="empty">
                <span>{{ 'No branch matches these filters.' | t }}</span>
                <button type="button" class="link" (click)="filter.set(noFilter)">
                  {{ 'Show them all' | t }}
                </button>
              </div>
            }
          </div>
          <p class="kept">
            <app-icon name="pin" [size]="12" />
            {{
              'Never offered: main, master, develop, the base branch and {patterns}.'
                | t: { patterns: keptPatterns() }
            }}
          </p>
        } @else {
          <div class="review">
            <p class="hint">
              {{ 'Before deleting {count} branches:' | t: { count: selected().length } }}
            </p>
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
          </div>
        }
        <ng-container dialog-footer>
          @if (step() === 'choose') {
            <button type="button" class="button" [disabled]="store.deleting()" (click)="close()">
              {{ 'Remind me later' | t }}
            </button>
            <span class="spacer"></span>
            @if (hiddenSelected() > 0) {
              <span class="muted">{{
                '{count} selected out of view' | t: { count: hiddenSelected() }
              }}</span>
            }
            <button
              type="button"
              class="button primary"
              [disabled]="selected().length === 0 || store.deleting()"
              (click)="next()"
            >
              {{
                (reviewNeeded() ? 'Review {count} branches…' : 'Delete {count} branches')
                  | t: { count: selected().length }
              }}
            </button>
          } @else {
            <button
              type="button"
              class="button"
              [disabled]="store.deleting()"
              (click)="step.set('choose')"
            >
              {{ 'Back' | t }}
            </button>
            <span class="spacer"></span>
            <button
              type="button"
              class="button danger"
              [disabled]="store.deleting() || (summary().onlyCopy.length > 0 && !acknowledged())"
              (click)="deleteSelected()"
            >
              {{
                (store.deleting() ? 'Deleting…' : 'Delete {count} branches')
                  | t: { count: selected().length }
              }}
            </button>
          }
        </ng-container>
      </app-dialog-frame>
    }
  `,
  styles: `
    .hint {
      margin: 0 0 var(--space-4);
      color: var(--color-text-subtle);
    }
    .toolbar {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: var(--space-3);
      margin-bottom: var(--space-4);
    }
    .search {
      display: flex;
      flex: 1;
      align-items: center;
      gap: var(--space-2);
      min-width: 180px;
      color: var(--color-text-muted);
    }
    .search input {
      flex: 1;
    }
    .list {
      max-height: 46vh;
      overflow-y: auto;
    }
    .project {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      margin: var(--space-4) 0 var(--space-2);
      padding: 0 var(--space-4);
      color: var(--color-text-strong);
      font-weight: 600;
      cursor: pointer;
    }
    .count {
      color: var(--color-text-muted);
      font-weight: 400;
    }
    ul {
      margin: 0;
      padding: 0;
      list-style: none;
    }
    li {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      padding-right: var(--space-3);
      border-radius: var(--radius-md);
    }
    li:hover,
    li:focus-within {
      background: var(--color-hover);
    }
    li.selected {
      background: var(--color-selection);
    }
    li label {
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
    li:hover .keep,
    li:focus-within .keep {
      opacity: 1;
    }
    .keep:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    .empty {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: var(--space-3);
      padding: var(--space-6);
      color: var(--color-text-subtle);
    }
    .link {
      padding: 0;
      border: none;
      background: none;
      color: var(--color-accent);
      cursor: pointer;
    }
    .kept {
      display: flex;
      align-items: center;
      gap: var(--space-2);
      margin: var(--space-4) 0 0;
      color: var(--color-text-muted);
      font-size: var(--text-xs);
    }
    .consequences {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
      margin-bottom: var(--space-5);
    }
    .consequences li {
      align-items: flex-start;
      gap: var(--space-3);
      padding: var(--space-3) var(--space-4);
      background: var(--color-surface);
    }
    .consequences li:hover {
      background: var(--color-surface);
    }
    .consequences .safe app-icon {
      color: var(--color-success);
    }
    .consequences .caution app-icon,
    .consequences .risky app-icon {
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
    .spacer {
      flex: 1;
    }
    .muted {
      color: var(--color-text-muted);
      font-size: var(--text-xs);
    }
  `,
})
export class StaleBranchesDialog {
  protected readonly store = inject(StaleBranchesStore);
  protected readonly projects = inject(ProjectsStore);
  private readonly i18n = inject(I18nStore);

  protected readonly statusOptions = STATUS_OPTIONS;
  protected readonly locationOptions = LOCATION_OPTIONS;
  protected readonly noFilter = NO_FILTER;
  protected readonly label = branchLabel;
  protected readonly risk = riskOf;

  protected readonly step = signal<'choose' | 'review'>('choose');
  protected readonly filter = signal<BranchFilter>(NO_FILTER);
  protected readonly acknowledged = signal(false);
  /** Choices the user made; the others follow whether the branch is merged. */
  private readonly choices = signal<Record<string, boolean>>({});

  protected readonly shown = computed(() => filterBranches(this.store.stale(), this.filter()));
  protected readonly projectOptions = computed<SelectMenuOption<string>[]>(() => [
    { value: '', label: this.i18n.t('All projects') },
    ...this.store.stale().map(({ projectId }) => ({
      value: projectId,
      label: this.projects.find(projectId)?.name ?? '',
    })),
  ]);
  /** Every selected branch, the filtered out ones included: they go too. */
  protected readonly selected = computed<ProjectBranch[]>(() =>
    this.store
      .stale()
      .flatMap(({ projectId, branches }) =>
        branches
          .filter((branch) => this.isSelected(projectId, branch))
          .map((branch) => ({ projectId, branch })),
      ),
  );
  protected readonly hiddenSelected = computed(() => {
    const shown = new Set(
      this.shown().flatMap(({ projectId, branches }) =>
        branches.map((branch) => branchKey(projectId, branch)),
      ),
    );
    return this.selected().filter(
      ({ projectId, branch }) => !shown.has(branchKey(projectId, branch)),
    ).length;
  });
  protected readonly reviewNeeded = computed(() => needsReview(this.selected()));
  protected readonly summary = computed(() => summarize(this.selected()));
  protected readonly keptPatterns = computed(() => this.store.kept().join(', ') || '—');

  protected setFilter(change: Partial<BranchFilter>): void {
    this.filter.update((filter) => ({ ...filter, ...change }));
  }

  protected since(branch: StaleBranch): string {
    return timeSince(branch.lastCommitAt, this.i18n.language());
  }

  protected isSelected(projectId: string, branch: StaleBranch): boolean {
    return this.choices()[branchKey(projectId, branch)] ?? branch.merged;
  }

  protected toggle(projectId: string, branch: StaleBranch, selected: boolean): void {
    this.choices.update((choices) => ({ ...choices, [branchKey(projectId, branch)]: selected }));
  }

  protected allSelected(projectId: string, branches: StaleBranch[]): boolean {
    return branches.every((branch) => this.isSelected(projectId, branch));
  }

  protected someSelected(projectId: string, branches: StaleBranch[]): boolean {
    return (
      !this.allSelected(projectId, branches) &&
      branches.some((branch) => this.isSelected(projectId, branch))
    );
  }

  /** Ticks or unticks every branch shown of a project. */
  protected selectAll(projectId: string, branches: StaleBranch[], selected: boolean): void {
    this.choices.update((choices) => {
      const next = { ...choices };
      for (const branch of branches) {
        next[branchKey(projectId, branch)] = selected;
      }
      return next;
    });
  }

  protected names(branches: ProjectBranch[]): string {
    return branches.map(({ branch }) => branchLabel(branch)).join(', ');
  }

  /** Merged local branches go at once; anything else is reviewed first. */
  protected async next(): Promise<void> {
    if (this.reviewNeeded()) {
      this.acknowledged.set(false);
      this.step.set('review');
      return;
    }
    await this.deleteSelected();
  }

  protected async deleteSelected(): Promise<void> {
    await this.store.delete(this.selected());
    this.step.set('choose');
    this.choices.set({});
    if (this.store.count() === 0) {
      this.store.close();
    }
  }

  protected close(): void {
    this.step.set('choose');
    this.store.close();
  }
}

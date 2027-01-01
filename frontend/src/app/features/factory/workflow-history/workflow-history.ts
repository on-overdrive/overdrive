import { Component, computed, inject, signal } from '@angular/core';
import type { KeptWorkflow } from '@backend/features/workflows';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { timeSince } from '@shared/time-since';
import { WorkflowCard, type CardWorkflow } from '../workflow-card/workflow-card';
import { WorkflowHistoryStore } from '../workflow-history-store';

/** The recent workflows shown before the user asks for all of them. */
const RECENT_COUNT = 6;

/** The favorite and recent workflows, to open again. */
@Component({
  selector: 'app-workflow-history',
  imports: [TranslatePipe, IconButton, WorkflowCard],
  templateUrl: './workflow-history.html',
  styleUrl: './workflow-history.css',
})
export class WorkflowHistory {
  protected readonly history = inject(WorkflowHistoryStore);
  private readonly i18n = inject(I18nStore);

  private readonly showingAll = signal(false);
  protected readonly hiddenCount = computed(() =>
    this.showingAll() ? 0 : Math.max(0, this.history.recent().length - RECENT_COUNT),
  );
  protected readonly sections = computed(() => {
    const recent = this.history.recent();
    return [
      { title: 'Favorites', entries: this.history.favorites() },
      { title: 'Recent', entries: this.showingAll() ? recent : recent.slice(0, RECENT_COUNT) },
    ]
      .filter((section) => section.entries.length > 0)
      .map(({ title, entries }) => ({
        title,
        entries: entries.map((kept) => ({ kept, card: this.cardOf(kept) })),
      }));
  });

  constructor() {
    void this.history.load();
  }

  protected showAll(): void {
    this.showingAll.set(true);
  }

  private cardOf({ workflow, open, updatedAt }: KeptWorkflow): CardWorkflow {
    const changed = new Date(updatedAt).getTime() > 0;
    const description = [
      open && this.i18n.t('In the factory'),
      changed &&
        this.i18n.t('Changed {when}', { when: timeSince(updatedAt, this.i18n.language()) }),
    ]
      .filter(Boolean)
      .join(' · ');
    return { ...workflow, description, stages: workflow.stages ?? [] };
  }
}

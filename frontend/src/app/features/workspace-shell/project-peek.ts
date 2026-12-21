import { computed, signal, type Signal } from '@angular/core';
import type { CompactProject } from './compact-project';

/** How long the card stays once the pointer leaves, in milliseconds. */
const CLOSE_DELAY = 180;
/** Room kept between the card and the window's edges, in pixels. */
const MARGIN = 8;
/** The card moves up rather than show less than this, in pixels. */
const MINIMUM_CARD_HEIGHT = 160;

/** The card of a project, where it shows. */
export interface PeekedProject {
  entry: CompactProject;
  top: number;
  left: number;
  maximumHeight: number;
}

/**
 * The card of a project beside the compact column, open while the pointer
 * or the focus is on the project or on the card.
 */
export class ProjectPeek {
  private readonly opened = signal<{ id: string; top: number; left: number } | undefined>(
    undefined,
  );
  private closeTimer: ReturnType<typeof setTimeout> | undefined;
  /** The project whose workspaces show on the card, where it shows. */
  readonly peeked: Signal<PeekedProject | undefined>;

  constructor(entries: Signal<CompactProject[]>) {
    this.peeked = computed(() => {
      const opened = this.opened();
      const entry = entries().find((candidate) => candidate.project.id === opened?.id);
      if (!opened || !entry) {
        return undefined;
      }
      const top = Math.max(MARGIN, Math.min(opened.top, window.innerHeight - MINIMUM_CARD_HEIGHT));
      return { entry, top, left: opened.left, maximumHeight: window.innerHeight - top - MARGIN };
    });
  }

  /** Shows the card of a project beside its section of the column. */
  open(projectId: string, event: Event): void {
    this.cancelClose();
    const section = event.currentTarget as HTMLElement;
    const bounds = section.getBoundingClientRect();
    const column = (section.closest('nav') ?? section).getBoundingClientRect();
    this.opened.set({ id: projectId, top: bounds.top - 8, left: column.right + 6 });
  }

  /** Leaves time to move the pointer from the column to the card. */
  scheduleClose(): void {
    this.cancelClose();
    this.closeTimer = setTimeout(() => this.opened.set(undefined), CLOSE_DELAY);
  }

  cancelClose(): void {
    clearTimeout(this.closeTimer);
  }

  close(): void {
    this.cancelClose();
    this.opened.set(undefined);
  }
}

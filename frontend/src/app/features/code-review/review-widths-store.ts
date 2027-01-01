import { Injectable, effect, signal } from '@angular/core';

const WIDTHS_STORAGE_KEY = 'overdrive.review.widths';

/** Width limits of the columns of the review, in pixels. */
export const FILE_LIST_WIDTH = { minimum: 160, default: 240, maximum: 520 };
export const REVIEW_SIDE_WIDTH = { minimum: 240, default: 280, maximum: 640 };

interface Limits {
  minimum: number;
  default: number;
  maximum: number;
}

/**
 * How wide the user made the list of files and the side panel of the review,
 * and whether the list is hidden.
 */
@Injectable({ providedIn: 'root' })
export class ReviewWidthsStore {
  readonly fileList = signal(readWidth('fileList', FILE_LIST_WIDTH));
  readonly sidePanel = signal(readWidth('sidePanel', REVIEW_SIDE_WIDTH));
  readonly fileListHidden = signal(readHidden());

  constructor() {
    effect(() => {
      try {
        localStorage.setItem(
          WIDTHS_STORAGE_KEY,
          JSON.stringify({
            fileList: this.fileList(),
            sidePanel: this.sidePanel(),
            fileListHidden: this.fileListHidden(),
          }),
        );
      } catch {
        // The widths last until the window closes.
      }
    });
  }

  /** The handle sits at the end of the list: dragging it further widens it. */
  resizeFileList(delta: number): void {
    this.fileList.update((width) => clamp(width + delta, FILE_LIST_WIDTH));
  }

  /** The handle sits at the start of the side panel: dragging it back widens it. */
  resizeSidePanel(delta: number): void {
    this.sidePanel.update((width) => clamp(width - delta, REVIEW_SIDE_WIDTH));
  }

  toggleFileList(): void {
    this.fileListHidden.update((hidden) => !hidden);
  }

  resetFileList(): void {
    this.fileList.set(FILE_LIST_WIDTH.default);
  }

  resetSidePanel(): void {
    this.sidePanel.set(REVIEW_SIDE_WIDTH.default);
  }
}

function clamp(width: number, limits: Limits): number {
  return Math.min(limits.maximum, Math.max(limits.minimum, width));
}

function readHidden(): boolean {
  try {
    return JSON.parse(localStorage.getItem(WIDTHS_STORAGE_KEY) ?? '{}')?.fileListHidden === true;
  } catch {
    return false;
  }
}

function readWidth(key: 'fileList' | 'sidePanel', limits: Limits): number {
  try {
    const stored = JSON.parse(localStorage.getItem(WIDTHS_STORAGE_KEY) ?? '{}') as Record<
      string,
      unknown
    >;
    const width = stored[key];
    return typeof width === 'number' && Number.isFinite(width)
      ? clamp(width, limits)
      : limits.default;
  } catch {
    return limits.default;
  }
}

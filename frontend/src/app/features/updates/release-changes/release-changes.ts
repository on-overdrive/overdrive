import { Component, input } from '@angular/core';
import type { ChangelogVersion } from '@backend/features/updates';
import { parseInlineMarkdown, type InlineSegment } from '@shared/inline-markdown';
import { openExternalUrl } from '@core/runtime/external-link';

/** What each version brings since the running one, newest first. */
@Component({
  selector: 'app-release-changes',
  templateUrl: './release-changes.html',
  styleUrl: './release-changes.css',
})
export class ReleaseChanges {
  readonly versions = input.required<ChangelogVersion[]>();

  protected segments(text: string): InlineSegment[] {
    return parseInlineMarkdown(text);
  }

  protected open(event: Event, segment: InlineSegment): void {
    event.preventDefault();
    if (segment.kind === 'link') {
      void openExternalUrl(segment.href);
    }
  }
}

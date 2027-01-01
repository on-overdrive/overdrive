import { NgTemplateOutlet } from '@angular/common';
import { Component, computed, input } from '@angular/core';
import { parseInlineMarkdown, type InlineSegment } from '@shared/inline-markdown';
import { ChatCodeBlock } from '../chat-code-block/chat-code-block';
import { ChatDiagram } from '../chat-diagram/chat-diagram';
import { DIAGRAM_LANGUAGE } from '../diagram-drawing';
import { parseMarkdownBlocks, type ListItem } from '../chat-markdown';
import { openExternalUrl } from '@core/runtime/external-link';

const BULLETS = ['•', '◦', '▪'];

/** Markdown written by an agent, drawn through bindings and never as HTML. */
@Component({
  selector: 'app-markdown-text',
  templateUrl: './markdown-text.html',
  styleUrl: './markdown-text.css',
  imports: [ChatCodeBlock, ChatDiagram, NgTemplateOutlet],
})
export class MarkdownText {
  readonly text = input.required<string>();
  protected readonly diagramLanguage = DIAGRAM_LANGUAGE;
  protected readonly blocks = computed(() => parseMarkdownBlocks(this.text()));

  /** "3." for a numbered item; a bullet that changes with the depth otherwise. */
  protected markerOf(item: ListItem): string {
    return item.ordered ? `${item.number}.` : BULLETS[item.depth % BULLETS.length];
  }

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

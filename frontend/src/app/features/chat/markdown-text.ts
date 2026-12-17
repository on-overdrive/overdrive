import { NgTemplateOutlet } from '@angular/common';
import { Component, computed, input } from '@angular/core';
import { parseInlineMarkdown, type InlineSegment } from '@shared/inline-markdown';
import { ChatCodeBlock } from './chat-code-block';
import { parseMarkdownBlocks, type ListItem } from './chat-markdown';
import { openExternalUrl } from '@core/runtime/external-link';

const BULLETS = ['•', '◦', '▪'];

/** Markdown written by an agent, drawn through bindings and never as HTML. */
@Component({
  selector: 'app-markdown-text',
  template: `
    <ng-template #inline let-text>
      @for (segment of segments(text); track $index) {
        @switch (segment.kind) {
          @case ('code') {
            <code [class.strong]="segment.strong" [class.emphasis]="segment.emphasis">{{
              segment.text
            }}</code>
          }
          @case ('strong') {
            <strong>{{ segment.text }}</strong>
          }
          @case ('emphasis') {
            <em>{{ segment.text }}</em>
          }
          @case ('link') {
            <a
              href=""
              [class.strong]="segment.strong"
              [class.emphasis]="segment.emphasis"
              (click)="open($event, segment)"
              >{{ segment.text }}</a
            >
          }
          @default {
            <span>{{ segment.text }}</span>
          }
        }
      }
    </ng-template>
    @for (block of blocks(); track $index) {
      @switch (block.kind) {
        @case ('heading') {
          <p class="heading">
            <ng-container *ngTemplateOutlet="inline; context: { $implicit: block.text }" />
          </p>
        }
        @case ('list') {
          <ul class="list">
            @for (item of block.items; track $index) {
              <li [style.margin-left.em]="item.depth * 1.4">
                <span class="marker" [class.number]="item.ordered">{{ markerOf(item) }}</span>
                <span
                  ><ng-container *ngTemplateOutlet="inline; context: { $implicit: item.text }"
                /></span>
              </li>
            }
          </ul>
        }
        @case ('table') {
          <div class="table">
            <table>
              <thead>
                <tr>
                  @for (cell of block.header; track $index; let column = $index) {
                    <th [style.text-align]="block.alignments[column] || null">
                      <ng-container *ngTemplateOutlet="inline; context: { $implicit: cell }" />
                    </th>
                  }
                </tr>
              </thead>
              <tbody>
                @for (row of block.rows; track $index) {
                  <tr>
                    @for (cell of row; track $index; let column = $index) {
                      <td [style.text-align]="block.alignments[column] || null">
                        <ng-container *ngTemplateOutlet="inline; context: { $implicit: cell }" />
                      </td>
                    }
                  </tr>
                }
              </tbody>
            </table>
          </div>
        }
        @case ('code') {
          <app-chat-code-block [text]="block.text" [language]="block.language" />
        }
        @case ('quote') {
          <blockquote>
            <ng-container *ngTemplateOutlet="inline; context: { $implicit: block.text }" />
          </blockquote>
        }
        @default {
          <p><ng-container *ngTemplateOutlet="inline; context: { $implicit: block.text }" /></p>
        }
      }
    }
  `,
  styles: `
    :host {
      display: block;
      line-height: 1.55;
      overflow-wrap: anywhere;
    }
    p,
    ul,
    blockquote {
      margin: 0 0 var(--space-4);
      white-space: pre-wrap;
    }
    :host > :last-child {
      margin-bottom: 0;
    }
    .list {
      padding: 0;
      list-style: none;
      white-space: normal;
    }
    .list li {
      display: flex;
      gap: var(--space-3);
      margin-bottom: var(--space-1);
    }
    .marker {
      flex: none;
      min-width: 1em;
      color: var(--color-text-subtle);
      text-align: center;
    }
    .marker.number {
      min-width: 1.4em;
      font-variant-numeric: tabular-nums;
      text-align: right;
    }
    .table {
      margin: 0 0 var(--space-4);
      overflow-x: auto;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
    }
    table {
      width: 100%;
      border-collapse: collapse;
      font-size: 0.95em;
    }
    th,
    td {
      /* Long words widen their column rather than squeeze the others to a
         letter wide; the table scrolls when it overflows. */
      overflow-wrap: break-word;
      padding: var(--space-2) var(--space-3);
      border-bottom: 1px solid var(--color-border);
      text-align: left;
      vertical-align: top;
    }
    th {
      background: var(--color-hover);
      color: var(--color-text-strong);
      font-weight: 600;
    }
    td + td,
    th + th {
      border-left: 1px solid var(--color-border);
    }
    td a {
      overflow-wrap: anywhere;
    }
    tbody tr:last-child td {
      border-bottom: none;
    }
    .heading {
      color: var(--color-text-strong);
      font-weight: 600;
    }
    code {
      padding: 0 4px;
      border-radius: var(--radius-sm);
      background: var(--color-hover);
      font-family: var(--font-mono);
      font-size: 0.92em;
    }
    blockquote {
      padding-left: var(--space-4);
      border-left: 3px solid var(--color-border-strong);
      color: var(--color-text-muted);
    }
    a {
      color: var(--color-accent);
    }
    .strong {
      font-weight: 600;
    }
    .emphasis {
      font-style: italic;
    }
  `,
  imports: [ChatCodeBlock, NgTemplateOutlet],
})
export class MarkdownText {
  readonly text = input.required<string>();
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

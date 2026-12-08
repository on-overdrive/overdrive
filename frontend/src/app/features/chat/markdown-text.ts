import { NgTemplateOutlet } from '@angular/common';
import { Component, computed, input } from '@angular/core';
import { Browser } from '@wailsio/runtime';
import { parseInlineMarkdown, type InlineSegment } from '@shared/inline-markdown';
import { parseMarkdownBlocks } from './chat-markdown';

/** Markdown written by an agent, drawn through bindings and never as HTML. */
@Component({
  selector: 'app-markdown-text',
  template: `
    <ng-template #inline let-text>
      @for (segment of segments(text); track $index) {
        @switch (segment.kind) {
          @case ('code') {
            <code>{{ segment.text }}</code>
          }
          @case ('strong') {
            <strong>{{ segment.text }}</strong>
          }
          @case ('emphasis') {
            <em>{{ segment.text }}</em>
          }
          @case ('link') {
            <a href="" (click)="open($event, segment)">{{ segment.text }}</a>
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
          @if (block.ordered) {
            <ol>
              @for (item of block.items; track $index) {
                <li><ng-container *ngTemplateOutlet="inline; context: { $implicit: item }" /></li>
              }
            </ol>
          } @else {
            <ul>
              @for (item of block.items; track $index) {
                <li><ng-container *ngTemplateOutlet="inline; context: { $implicit: item }" /></li>
              }
            </ul>
          }
        }
        @case ('code') {
          <pre><code>{{ block.text }}</code></pre>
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
    ol,
    pre,
    blockquote {
      margin: 0 0 var(--space-4);
      white-space: pre-wrap;
    }
    :host > :last-child {
      margin-bottom: 0;
    }
    ul,
    ol {
      padding-left: var(--space-7);
    }
    .heading {
      color: var(--color-text-strong);
      font-weight: 600;
    }
    code {
      padding: 0 3px;
      border-radius: var(--radius-sm);
      background: var(--color-hover);
      font-family: var(--font-mono);
      font-size: 0.92em;
    }
    pre {
      padding: var(--space-4);
      overflow-x: auto;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-window);
      white-space: pre;
    }
    pre code {
      padding: 0;
      background: none;
    }
    blockquote {
      padding-left: var(--space-4);
      border-left: 3px solid var(--color-border-strong);
      color: var(--color-text-muted);
    }
    a {
      color: var(--color-accent);
    }
  `,
  imports: [NgTemplateOutlet],
})
export class MarkdownText {
  readonly text = input.required<string>();
  protected readonly blocks = computed(() => parseMarkdownBlocks(this.text()));

  protected segments(text: string): InlineSegment[] {
    return parseInlineMarkdown(text);
  }

  protected open(event: Event, segment: InlineSegment): void {
    event.preventDefault();
    if (segment.kind === 'link') {
      void Browser.OpenURL(segment.href);
    }
  }
}

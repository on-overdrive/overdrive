import {
  Component,
  ElementRef,
  ViewEncapsulation,
  computed,
  inject,
  input,
  output,
} from '@angular/core';
import { linkTarget, markdownHtml, sectionName } from './markdown-html';
import { openExternalUrl } from '@core/runtime/external-link';

/** A Markdown file as it reads, its HTML sanitized by Angular. */
@Component({
  selector: 'app-markdown-preview',
  template: `<article [innerHTML]="html()" (click)="follow($event)"></article>`,
  // The elements come from the file, out of reach of scoped styles.
  encapsulation: ViewEncapsulation.None,
  host: { tabindex: '0' },
  styles: `
    app-markdown-preview {
      display: block;
      overflow: auto;
      outline: none;
      user-select: text;

      article {
        max-width: 860px;
        margin: 0 auto;
        padding: var(--space-6) var(--space-7);
        color: var(--color-text);
        font-size: var(--text-md);
        line-height: 1.6;
        overflow-wrap: anywhere;
      }
      article > :first-child {
        margin-top: 0;
      }
      h1,
      h2,
      h3,
      h4,
      h5,
      h6 {
        margin: 1.5em 0 0.6em;
        color: var(--color-text-strong);
        font-size: 1em;
        font-weight: 600;
        line-height: 1.3;
      }
      h1 {
        font-size: 1.8em;
      }
      h2 {
        font-size: 1.4em;
      }
      h3 {
        font-size: 1.15em;
      }
      h1,
      h2 {
        padding-bottom: 0.3em;
        border-bottom: 1px solid var(--color-border);
      }
      p,
      ul,
      ol,
      pre,
      table,
      blockquote {
        margin: 0 0 1em;
      }
      ul,
      ol {
        padding-left: 1.8em;
      }
      li > ul,
      li > ol {
        margin-bottom: 0;
      }
      a {
        color: var(--color-accent);
      }
      img {
        max-width: 100%;
      }
      hr {
        margin: 1.5em 0;
        border: none;
        border-top: 1px solid var(--color-border);
      }
      code {
        padding: 0.1em 0.35em;
        border-radius: var(--radius-sm);
        background: var(--color-hover);
        font-family: var(--font-mono);
        font-size: 0.9em;
      }
      pre {
        padding: var(--space-4);
        overflow-x: auto;
        border: 1px solid var(--color-border);
        border-radius: var(--radius-md);
        background: var(--color-field);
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
      table {
        display: block;
        overflow-x: auto;
        border-collapse: collapse;
      }
      th,
      td {
        padding: var(--space-2) var(--space-4);
        border: 1px solid var(--color-border);
      }
      th {
        background: var(--color-hover);
        color: var(--color-text-strong);
        font-weight: 600;
      }
    }
  `,
})
export class MarkdownPreview {
  readonly text = input.required<string>();
  readonly filePath = input.required<string>();
  /** A link to another file of the workspace was followed. */
  readonly fileRequested = output<string>();

  private readonly element = inject<ElementRef<HTMLElement>>(ElementRef);
  protected readonly html = computed(() => markdownHtml(this.text()));

  /** Follows a link out of the window, which would leave the application otherwise. */
  protected follow(event: MouseEvent): void {
    const link = (event.target as HTMLElement).closest('a');
    if (!link) {
      return;
    }
    event.preventDefault();
    const target = linkTarget(link.getAttribute('href') ?? '', this.filePath());
    if (target.kind === 'web') {
      void openExternalUrl(target.url);
    } else if (target.kind === 'file') {
      this.fileRequested.emit(target.path);
    } else if (target.kind === 'section') {
      this.scrollToSection(target.name);
    }
  }

  private scrollToSection(name: string): void {
    const headings = this.element.nativeElement.querySelectorAll('h1, h2, h3, h4, h5, h6');
    [...headings]
      .find((heading) => sectionName(heading.textContent ?? '') === name)
      ?.scrollIntoView({ block: 'start' });
  }
}

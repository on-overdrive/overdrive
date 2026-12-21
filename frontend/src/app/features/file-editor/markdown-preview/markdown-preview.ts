import {
  Component,
  ElementRef,
  ViewEncapsulation,
  computed,
  inject,
  input,
  output,
} from '@angular/core';
import { linkTarget, markdownHtml, sectionName } from '../markdown-html';
import { openExternalUrl } from '@core/runtime/external-link';

/** A Markdown file as it reads, its HTML sanitized by Angular. */
@Component({
  selector: 'app-markdown-preview',
  template: `<article [innerHTML]="html()" (click)="follow($event)"></article>`,
  // The elements come from the file, out of reach of scoped styles.
  encapsulation: ViewEncapsulation.None,
  host: { tabindex: '0' },
  styleUrl: './markdown-preview.css',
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

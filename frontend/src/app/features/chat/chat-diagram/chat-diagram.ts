import { Component, effect, inject, input, signal } from '@angular/core';
import { ThemeStore } from '@core/theme/theme-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { ChatCodeBlock } from '../chat-code-block/chat-code-block';
import { DIAGRAM_LANGUAGE, drawDiagram, type Diagram } from '../diagram-drawing';
import { ImagePreview } from '@shared/image-preview/image-preview';

/**
 * A Mermaid diagram of a message, drawn in place of its code, which a button
 * shows again. A click opens it larger. Its code shows until it is drawn, and
 * stays when it cannot be.
 */
@Component({
  selector: 'app-chat-diagram',
  imports: [ChatCodeBlock, IconButton, ImagePreview, TranslatePipe],
  templateUrl: './chat-diagram.html',
  styleUrl: './chat-diagram.css',
})
export class ChatDiagram {
  readonly source = input.required<string>();

  private readonly theme = inject(ThemeStore);
  protected readonly language = DIAGRAM_LANGUAGE;
  protected readonly diagram = signal<Diagram | null>(null);
  protected readonly showsCode = signal(false);
  protected readonly enlarged = signal(false);
  private latestDrawing = 0;

  constructor() {
    effect(() => {
      // A custom theme changes the colours without changing the appearance.
      this.theme.customTheme();
      void this.draw(this.source(), this.theme.appearance() === 'dark');
    });
  }

  private async draw(source: string, dark: boolean): Promise<void> {
    const drawing = ++this.latestDrawing;
    const diagram = await drawDiagram(source, dark).catch(() => null);
    if (drawing === this.latestDrawing) {
      this.diagram.set(diagram);
    }
  }
}

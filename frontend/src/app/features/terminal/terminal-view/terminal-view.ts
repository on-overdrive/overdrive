import {
  afterNextRender,
  Component,
  DestroyRef,
  effect,
  ElementRef,
  inject,
  input,
  output,
  viewChild,
} from '@angular/core';
import { FontSizeStore } from '@core/theme/font-size-store';
import { FontStore } from '@core/theme/font-store';
import { ThemeStore } from '@core/theme/theme-store';
import { PromptSuggestionsStore } from '@core/workspace/prompt-suggestions-store';
import { TerminalOutputRouter } from '../terminal-output-router';
import { TerminalSession, type ShellToStart } from '../terminal-session';

/** Draws one backend terminal with xterm.js. */
@Component({
  selector: 'app-terminal-view',
  template: '<div class="terminal-host" #host></div>',
  host: { 'data-file-drop-target': '', '[attr.data-terminal-id]': 'terminalId()' },
  styleUrl: './terminal-view.css',
})
export class TerminalView {
  readonly terminalId = input.required<string>();
  readonly focused = input(false);
  /** Each new value takes the focus again, even when the view already has it. */
  readonly focusRequest = input(0);
  /** Set for a shell pane: the view starts the shell at its own size. */
  readonly shell = input<ShellToStart | undefined>(undefined);
  readonly exited = output<number>();

  private readonly host = viewChild.required<ElementRef<HTMLElement>>('host');
  private readonly router = inject(TerminalOutputRouter);
  private readonly suggestions = inject(PromptSuggestionsStore);
  private readonly themeStore = inject(ThemeStore);
  private readonly fontSize = inject(FontSizeStore);
  private readonly fontStore = inject(FontStore);
  private session: TerminalSession | undefined;

  constructor() {
    afterNextRender(() => {
      this.session = new TerminalSession(
        this.terminalId(),
        this.router,
        this.themeStore.terminalTheme(),
        this.fontSize.size(),
        (exitCode) => this.exited.emit(exitCode),
        (suggestion) => this.suggestions.set(this.terminalId(), suggestion),
      );
      void this.session.attach(this.host().nativeElement, this.shell()).then(() => {
        if (this.focused()) {
          this.session?.focus();
        }
      });
    });

    effect(() => {
      const theme = this.themeStore.terminalTheme();
      this.session?.setTheme(theme);
    });

    effect(() => {
      const size = this.fontSize.size();
      this.session?.setFontSize(size);
    });

    effect(() => {
      this.fontStore.fonts();
      this.session?.refreshFont();
    });

    effect(() => {
      this.focusRequest();
      if (this.focused()) {
        this.session?.focus();
      }
    });

    inject(DestroyRef).onDestroy(() => this.session?.dispose());
  }

  focus(): void {
    this.session?.focus();
  }
}

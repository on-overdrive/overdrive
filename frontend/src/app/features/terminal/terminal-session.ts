import { FitAddon } from '@xterm/addon-fit';
import { WebLinksAddon } from '@xterm/addon-web-links';
import { WebglAddon } from '@xterm/addon-webgl';
import { Terminal, type ITheme } from '@xterm/xterm';
import { Browser } from '@wailsio/runtime';
import { Service as TerminalService } from '@backend/features/terminals';
import { decodeBase64 } from '@core/runtime/base64';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { OutputSequencer } from './output-sequencer';
import type { TerminalOutputRouter } from './terminal-output-router';

const SCROLLBACK_LINES = 10_000;
const FONT_SIZE = 13;
const RESIZE_DEBOUNCE_MILLISECONDS = 50;

/**
 * Connects one xterm.js instance to one backend terminal: output, keyboard
 * input, resizing and the snapshot drawn when the view is created.
 */
export class TerminalSession {
  private readonly terminal: Terminal;
  private readonly fitAddon = new FitAddon();
  private readonly sequencer: OutputSequencer;
  private readonly disposers: (() => void)[] = [];
  private resizeTimer: ReturnType<typeof setTimeout> | undefined;

  constructor(
    private readonly terminalId: string,
    router: TerminalOutputRouter,
    theme: ITheme,
    private readonly onExit: (exitCode: number) => void,
  ) {
    this.terminal = new Terminal({
      allowProposedApi: true,
      cursorBlink: true,
      fontFamily: getComputedStyle(document.documentElement).getPropertyValue('--font-mono'),
      fontSize: FONT_SIZE,
      macOptionIsMeta: true,
      scrollback: SCROLLBACK_LINES,
      theme,
    });
    this.sequencer = new OutputSequencer((bytes) => this.terminal.write(bytes));

    this.disposers.push(
      router.register(terminalId, {
        output: (event) => this.sequencer.receive(event.offset, decodeBase64(event.data)),
        exited: (event) => this.onExit(event.exitCode),
      }),
    );
    const input = this.terminal.onData((data) => void TerminalService.Write(terminalId, data));
    this.disposers.push(() => input.dispose());
  }

  /** Opens the terminal in an element and draws the recent output. */
  async attach(element: HTMLElement): Promise<void> {
    this.terminal.loadAddon(this.fitAddon);
    this.terminal.loadAddon(new WebLinksAddon((_event, url) => void Browser.OpenURL(url)));
    this.terminal.open(element);
    this.loadRenderer();
    this.fit();

    const observer = new ResizeObserver(() => this.scheduleFit());
    observer.observe(element);
    this.disposers.push(() => observer.disconnect());

    if (!inDesktopHost()) {
      this.sequencer.applySnapshot(new Uint8Array(), 0);
      return;
    }
    const snapshot = await TerminalService.Snapshot(this.terminalId);
    this.sequencer.applySnapshot(decodeBase64(snapshot.data), snapshot.endOffset);
  }

  focus(): void {
    this.terminal.focus();
  }

  setTheme(theme: ITheme): void {
    this.terminal.options.theme = theme;
  }

  dispose(): void {
    clearTimeout(this.resizeTimer);
    this.disposers.forEach((dispose) => dispose());
    this.terminal.dispose();
  }

  private loadRenderer(): void {
    try {
      const webgl = new WebglAddon();
      webgl.onContextLoss(() => webgl.dispose());
      this.terminal.loadAddon(webgl);
    } catch {
      // The DOM renderer stays in place when WebGL is unavailable.
    }
  }

  private scheduleFit(): void {
    clearTimeout(this.resizeTimer);
    this.resizeTimer = setTimeout(() => this.fit(), RESIZE_DEBOUNCE_MILLISECONDS);
  }

  private fit(): void {
    const dimensions = this.fitAddon.proposeDimensions();
    if (!dimensions || !dimensions.cols || !dimensions.rows) {
      return;
    }
    this.fitAddon.fit();
    if (inDesktopHost()) {
      void TerminalService.Resize(this.terminalId, dimensions.cols, dimensions.rows);
    }
  }
}

import { FitAddon } from '@xterm/addon-fit';
import { WebLinksAddon } from '@xterm/addon-web-links';
import { WebglAddon } from '@xterm/addon-webgl';
import { Terminal, type ITheme } from '@xterm/xterm';
import { Browser } from '@wailsio/runtime';
import { Service as TerminalService } from '@backend/features/terminals';
import { decodeBase64 } from '@core/runtime/base64';
import { inDesktopHost, onWindows } from '@core/runtime/desktop-host';
import { droppedPathsText } from './dropped-paths';
import { InputGate } from './input-gate';
import { OutputSequencer } from './output-sequencer';
import type { TerminalOutputRouter } from './terminal-output-router';

const SCROLLBACK_LINES = 10_000;

/** A shell the view starts itself, once it knows its size. */
export interface ShellToStart {
  taskId: string;
  workingDirectory: string;
  /** The shell to open; empty opens the default one. */
  shellIdentifier: string;
  started: () => void;
}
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
  private readonly input: InputGate;
  private readonly disposers: (() => void)[] = [];
  private resizeTimer: ReturnType<typeof setTimeout> | undefined;
  /** Whether the process exists, so its size can be sent to it. */
  private processReady = false;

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
    this.sequencer = new OutputSequencer((bytes, written) => this.terminal.write(bytes, written));
    this.input = new InputGate((data) => void TerminalService.Write(terminalId, data));

    this.disposers.push(
      router.register(terminalId, {
        output: (event) => this.sequencer.receive(event.offset, decodeBase64(event.data)),
        exited: (event) => this.onExit(event.exitCode),
        filesDropped: (event) => {
          // A paste, so agents take the paths as dropped files.
          this.terminal.paste(droppedPathsText(event.paths ?? [], onWindows()));
          this.terminal.focus();
        },
      }),
    );
    const input = this.terminal.onData(this.input.receive);
    this.disposers.push(() => input.dispose());
  }

  /**
   * Opens the terminal in an element and draws the recent output. A shell to
   * start is started only now, at the size of the element, so it never
   * redraws its prompt for another width.
   */
  async attach(element: HTMLElement, shell?: ShellToStart): Promise<void> {
    this.terminal.loadAddon(this.fitAddon);
    this.terminal.loadAddon(new WebLinksAddon((_event, url) => void Browser.OpenURL(url)));
    this.terminal.open(element);
    this.loadRenderer();
    this.fit();
    if (shell && inDesktopHost()) {
      await this.startShell(shell);
    }
    this.processReady = true;
    this.fit();

    const observer = new ResizeObserver(() => this.scheduleFit());
    observer.observe(element);
    this.disposers.push(() => observer.disconnect());

    if (!inDesktopHost()) {
      this.sequencer.applySnapshot(new Uint8Array(), 0);
      return;
    }
    const snapshot = await TerminalService.Snapshot(this.terminalId);
    this.sequencer.applySnapshot(
      decodeBase64(snapshot.data),
      snapshot.endOffset,
      snapshot.alreadyShown ? this.input.mute() : undefined,
    );
  }

  focus(): void {
    this.terminal.focus();
  }

  private async startShell(shell: ShellToStart): Promise<void> {
    const dimensions = this.fitAddon.proposeDimensions();
    try {
      const description = await TerminalService.OpenShell({
        terminalId: this.terminalId,
        taskId: shell.taskId,
        workingDirectory: shell.workingDirectory,
        shell: shell.shellIdentifier,
        columns: dimensions?.cols ?? 0,
        rows: dimensions?.rows ?? 0,
      });
      // An earlier view may have opened it, and it may have exited since.
      if (description.running) {
        shell.started();
      }
    } catch {
      // The pane stays empty; reopening it tries again.
    }
  }

  setTheme(theme: ITheme): void {
    this.terminal.options.theme = theme;
  }

  dispose(): void {
    clearTimeout(this.resizeTimer);
    this.sequencer.dispose();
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
    if (inDesktopHost() && this.processReady) {
      void TerminalService.Resize(this.terminalId, dimensions.cols, dimensions.rows);
    }
  }
}

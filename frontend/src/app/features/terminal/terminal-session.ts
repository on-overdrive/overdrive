import { FitAddon } from '@xterm/addon-fit';
import { WebLinksAddon } from '@xterm/addon-web-links';
import { WebglAddon } from '@xterm/addon-webgl';
import { Terminal, type ITheme } from '@xterm/xterm';
import { Clipboard } from '@wailsio/runtime';
import { Service as TerminalService } from '@backend/features/terminals';
import { decodeBase64, encodeBase64 } from '@core/runtime/base64';
import { inDesktopHost, onMacOS, onWindows } from '@core/runtime/desktop-host';
import { droppedPathsText } from './dropped-paths';
import { InputGate } from './input-gate';
import { OutputSequencer } from './output-sequencer';
import { readPromptSuggestion } from './prompt-suggestion';
import type { TerminalOutputRouter } from './terminal-output-router';
import { openExternalUrl } from '@core/runtime/external-link';

const SCROLLBACK_LINES = 10_000;
/** OSC 10 and 11, the questions about the foreground and background colors. */
const COLOR_QUERIES = [10, 11];

/** A shell the view starts itself, once it knows its size. */
export interface ShellToStart {
  taskId: string;
  workingDirectory: string;
  /** The shell to open; empty opens the default one. */
  shellIdentifier: string;
  started: () => void;
}
const RESIZE_DEBOUNCE_MILLISECONDS = 50;
/** How long the output rests before the prompt is read, drawn whole by then. */
const SUGGESTION_DEBOUNCE_MILLISECONDS = 150;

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
  private suggestionTimer: ReturnType<typeof setTimeout> | undefined;
  /** Whether the process exists, so its size can be sent to it. */
  private processReady = false;

  constructor(
    private readonly terminalId: string,
    router: TerminalOutputRouter,
    theme: ITheme,
    fontSize: number,
    private readonly onExit: (exitCode: number) => void,
    private readonly onSuggestion: (suggestion: string) => void,
  ) {
    this.terminal = new Terminal({
      allowProposedApi: true,
      cursorBlink: true,
      fontFamily: monospaceFont(),
      fontSize,
      macOptionIsMeta: true,
      scrollback: SCROLLBACK_LINES,
      theme,
      // Links an agent writes as OSC 8 hyperlinks open in the browser, not in the window.
      linkHandler: { activate: (_event, url) => void openExternalUrl(url) },
    });
    this.terminal.attachCustomKeyEventHandler((event) => this.handleClipboardKeys(event));
    // The backend answers the questions about the colors as the output
    // arrives, sooner than a reply from here, which programs often no longer
    // wait for: the shell would print it.
    for (const colorQuery of COLOR_QUERIES) {
      const handler = this.terminal.parser.registerOscHandler(colorQuery, (data) => data === '?');
      this.disposers.push(() => handler.dispose());
    }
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
    const parsed = this.terminal.onWriteParsed(() => {
      clearTimeout(this.suggestionTimer);
      this.suggestionTimer = setTimeout(
        () => this.onSuggestion(readPromptSuggestion(this.terminal)),
        SUGGESTION_DEBOUNCE_MILLISECONDS,
      );
    });
    this.disposers.push(() => parsed.dispose());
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
    this.terminal.loadAddon(new WebLinksAddon((_event, url) => void openExternalUrl(url)));
    this.terminal.open(element);
    this.loadRenderer();
    this.fit();
    if (shell && inDesktopHost()) {
      await this.startShell(shell);
    }
    this.processReady = true;
    this.fit();

    // Captured before xterm.js, which would paste the text of the clipboard only.
    const paste = (event: ClipboardEvent): void => this.pasteImage(event);
    element.addEventListener('paste', paste, true);
    this.disposers.push(() => element.removeEventListener('paste', paste, true));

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

  /** Larger characters leave fewer columns and rows in the same element. */
  setFontSize(fontSize: number): void {
    if (this.terminal.options.fontSize !== fontSize) {
      this.terminal.options.fontSize = fontSize;
      this.scheduleFit();
    }
  }

  /** Follows the monospace font of the settings; the cells change size with it. */
  refreshFont(): void {
    this.terminal.options.fontFamily = monospaceFont();
    this.fit();
  }

  dispose(): void {
    clearTimeout(this.resizeTimer);
    clearTimeout(this.suggestionTimer);
    this.onSuggestion('');
    this.sequencer.dispose();
    this.disposers.forEach((dispose) => dispose());
    this.terminal.dispose();
  }

  /**
   * Ctrl+C copies the selection, and sends an interrupt without one; Ctrl+V
   * lets the web view paste instead of typing ^V. Ctrl+Shift+C and V copy and
   * paste as in Linux terminals. macOS uses Command, which xterm.js leaves to
   * the web view.
   */
  private handleClipboardKeys(event: KeyboardEvent): boolean {
    if (onMacOS() || !event.ctrlKey || event.altKey || event.metaKey) {
      return true;
    }
    const key = event.key.toLowerCase();
    const plain = onWindows() && !event.shiftKey;
    if (key === 'c' && (event.shiftKey || (plain && this.terminal.hasSelection()))) {
      if (event.type === 'keydown') {
        event.preventDefault();
        const selection = this.terminal.getSelection();
        if (selection) {
          void Clipboard.SetText(selection);
          this.terminal.clearSelection();
        }
      }
      return false;
    }
    return !(key === 'v' && (event.shiftKey || plain));
  }

  /**
   * A terminal carries text only: an image of the clipboard is saved to a
   * file whose path is pasted, which agents attach as for a dropped image.
   */
  private pasteImage(event: ClipboardEvent): void {
    const data = event.clipboardData;
    const image = [...(data?.items ?? [])].find(
      (item) => item.kind === 'file' && item.type.startsWith('image/'),
    );
    const file = image?.getAsFile();
    if (!file || data?.getData('text/plain') || !inDesktopHost()) {
      return;
    }
    event.preventDefault();
    event.stopImmediatePropagation();
    void this.savePastedImage(file);
  }

  private async savePastedImage(file: File): Promise<void> {
    try {
      const path = await TerminalService.SavePastedImage({
        data: await encodeBase64(file),
        mediaType: file.type,
      });
      this.terminal.paste(droppedPathsText([path], onWindows()));
    } catch (error) {
      console.error('The pasted image could not be saved', error);
    }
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

/** The monospace token on the body, where the font chosen in the settings overrides it. */
function monospaceFont(): string {
  return getComputedStyle(document.body).getPropertyValue('--font-mono');
}

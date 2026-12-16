import { Injectable, computed, signal } from '@angular/core';
import {
  Service as DictationService,
  type DownloadProgress,
  type Status,
} from '@backend/features/dictation';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

const MODEL_STORAGE_KEY = 'overdrive.dictation.model';
const LANGUAGE_STORAGE_KEY = 'overdrive.dictation.language';
const ENABLED_STORAGE_KEY = 'overdrive.dictation.enabled';
const DEFAULT_MODEL = 'base';

/**
 * Voice dictation: whether whisper.cpp and a model are installed, the model
 * and language chosen, kept on this computer, and the model downloading.
 */
@Injectable({ providedIn: 'root' })
export class DictationStore {
  readonly status = signal<Status | undefined>(undefined);
  readonly model = signal(readStored(MODEL_STORAGE_KEY, DEFAULT_MODEL));
  readonly language = signal(readStored(LANGUAGE_STORAGE_KEY, 'auto'));
  /** Whether the chat offers dictation: off, its microphone button goes. */
  readonly enabled = signal(readStored(ENABLED_STORAGE_KEY, 'true') !== 'false');
  readonly download = signal<DownloadProgress | undefined>(undefined);

  /**
   * The model dictation uses: the one chosen when it is downloaded,
   * otherwise the first downloaded one.
   */
  readonly activeModel = computed(() => {
    const installed = (this.status()?.models ?? []).filter((model) => model.installed);
    return (
      (installed.find((model) => model.identifier === this.model()) ?? installed[0])?.identifier ??
      ''
    );
  });
  /** What dictation still needs: whisper.cpp, then a model; empty when ready. */
  readonly missing = computed<'' | 'program' | 'model'>(() => {
    if (!this.status()?.executable) {
      return 'program';
    }
    return this.activeModel() ? '' : 'model';
  });
  readonly ready = computed(() => this.missing() === '');

  constructor() {
    onRuntimeEvent('dictation:install-progress', () => void this.refresh());
    onRuntimeEvent<DownloadProgress>('dictation:download-progress', (progress) => {
      this.download.set(progress);
      if (progress.done) {
        void this.refresh();
      }
    });
  }

  async refresh(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    const status = await DictationService.Status();
    this.status.set(status);
    this.download.set(status.download ?? undefined);
  }

  /** Installs whisper.cpp, with Homebrew on macOS or the official build on Windows. */
  async installWhisper(): Promise<void> {
    await DictationService.InstallWhisper();
    await this.refresh();
  }

  async downloadModel(identifier: string): Promise<void> {
    await DictationService.DownloadModel(identifier);
    this.download.set({ model: identifier, received: 0, total: 0, done: false, failure: '' });
    this.setModel(identifier);
  }

  async cancelDownload(): Promise<void> {
    await DictationService.CancelDownload();
  }

  async deleteModel(identifier: string): Promise<void> {
    await DictationService.DeleteModel(identifier);
    await this.refresh();
  }

  setEnabled(enabled: boolean): void {
    this.enabled.set(enabled);
    store(ENABLED_STORAGE_KEY, String(enabled));
    if (enabled) {
      void this.refresh();
    }
  }

  setModel(identifier: string): void {
    this.model.set(identifier);
    store(MODEL_STORAGE_KEY, identifier);
  }

  setLanguage(language: string): void {
    this.language.set(language);
    store(LANGUAGE_STORAGE_KEY, language);
  }

  /** Turns a recording, a WAV file in base64, into text. */
  transcribe(recording: string): Promise<string> {
    return DictationService.Transcribe(recording, this.activeModel(), this.language());
  }
}

function readStored(key: string, fallback: string): string {
  try {
    return localStorage.getItem(key) || fallback;
  } catch {
    return fallback;
  }
}

function store(key: string, value: string): void {
  try {
    localStorage.setItem(key, value);
  } catch {
    // Without storage, the choice lasts until the window closes.
  }
}

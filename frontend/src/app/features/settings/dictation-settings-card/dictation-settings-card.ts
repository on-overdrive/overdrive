import { Component, computed, inject } from '@angular/core';
import type { Model } from '@backend/features/dictation';
import { DictationStore } from '@core/dictation/dictation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { onMacOS, onWindows } from '@core/runtime/desktop-host';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';

/** The languages Whisper is told to expect, each named in itself. */
const LANGUAGES = [
  { value: 'auto', label: 'Detect the language' },
  { value: 'en', label: 'English' },
  { value: 'fr', label: 'Français' },
  { value: 'es', label: 'Español' },
  { value: 'de', label: 'Deutsch' },
  { value: 'it', label: 'Italiano' },
  { value: 'pt', label: 'Português' },
  { value: 'nl', label: 'Nederlands' },
  { value: 'zh', label: '中文' },
  { value: 'ja', label: '日本語' },
  { value: 'ko', label: '한국어' },
  { value: 'ar', label: 'العربية' },
];

/**
 * Voice dictation in the chat: whisper.cpp, the Whisper model it runs on
 * this computer, and the language spoken.
 */
@Component({
  selector: 'app-dictation-settings-card',
  imports: [TranslatePipe, SelectMenu],
  templateUrl: './dictation-settings-card.html',
  styleUrls: ['../settings-section.css', '../settings-card.css', './dictation-settings-card.css'],
})
export class DictationSettingsCard {
  protected readonly store = inject(DictationStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  /** The names stay in their own language; only the detection is translated. */
  protected readonly languages = computed<SelectMenuOption<string>[]>(() =>
    LANGUAGES.map((language) => ({ ...language, label: this.i18n.t(language.label) })),
  );
  protected readonly installing = computed(() => {
    const install = this.store.status()?.install;
    return !!install && !install.done;
  });
  protected readonly busy = computed(() => {
    const download = this.store.download();
    return !!download && !download.done;
  });
  protected readonly percent = computed(() => {
    const download = this.store.download();
    return download?.total ? Math.floor((download.received / download.total) * 100) : 0;
  });
  protected readonly installHint = computed(() =>
    onMacOS()
      ? 'brew install whisper-cpp'
      : onWindows()
        ? 'github.com/ggml-org/whisper.cpp/releases → whisper-bin-x64.zip'
        : 'your package manager, or build github.com/ggml-org/whisper.cpp',
  );

  constructor() {
    void this.store.refresh();
  }

  protected downloading(model: Model): boolean {
    const download = this.store.download();
    return !!download && !download.done && download.model === model.identifier;
  }

  protected megabytes(bytes: number): number {
    return Math.round(bytes / 1_000_000);
  }

  protected refresh(): void {
    void this.store.refresh().catch((error) => this.toasts.showFailure(error));
  }

  protected async install(): Promise<void> {
    try {
      await this.store.installWhisper();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async download(model: Model): Promise<void> {
    try {
      await this.store.downloadModel(model.identifier);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async remove(model: Model): Promise<void> {
    try {
      await this.store.deleteModel(model.identifier);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

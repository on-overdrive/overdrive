import { Component, computed, inject } from '@angular/core';
import type { Model } from '@backend/features/dictation';
import { DictationStore } from '@core/dictation/dictation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { onMacOS, onWindows } from '@core/runtime/desktop-host';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';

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
  template: `
    <section>
      <h3 class="card-title">{{ 'Voice dictation' | t }}</h3>
      <div class="card">
        <label class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Dictate messages in the chat' | t }}</span>
            <span class="row-hint">{{
              'Shows the microphone of the chat. Off, Overdrive neither records nor transcribes.'
                | t
            }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [checked]="store.enabled()"
            (change)="store.setEnabled($any($event.target).checked)"
          />
        </label>
        @if (store.enabled()) {
          <div class="row">
            <span class="row-text">
              <span class="row-label">whisper.cpp</span>
              @if (store.status()?.executable; as executable) {
                <span class="row-hint">{{ executable }}</span>
              } @else if (installing()) {
                <span class="row-hint">{{
                  'Installing whisper.cpp… This takes a minute or two.' | t
                }}</span>
              } @else if (store.status()?.installer) {
                <span class="row-hint">{{
                  'Dictation runs whisper.cpp on this computer. It is not installed yet.' | t
                }}</span>
              } @else {
                <span class="row-hint">
                  {{
                    'Dictation runs whisper.cpp on this computer. Install it, then check again:' | t
                  }}
                  <code>{{ installHint() }}</code>
                </span>
              }
              @if (store.status()?.install?.failure; as failure) {
                <span class="row-hint failure-text">{{ failure }}</span>
              }
            </span>
            @if (!store.status()?.executable && store.status()?.installer) {
              <button
                type="button"
                class="button small primary"
                [disabled]="installing()"
                (click)="install()"
              >
                {{ (installing() ? 'Installing…' : 'Install whisper.cpp') | t }}
              </button>
            } @else {
              <button type="button" class="button small" (click)="refresh()">
                {{ 'Check again' | t }}
              </button>
            }
          </div>
          @for (model of store.status()?.models ?? []; track model.identifier) {
            <div class="row">
              <label class="row-text model">
                <input
                  type="radio"
                  name="dictation-model"
                  [checked]="store.activeModel() === model.identifier"
                  [disabled]="!model.installed"
                  (change)="store.setModel(model.identifier)"
                />
                <span class="row-text">
                  <span class="row-label">
                    {{ model.label | t }} <span class="size">{{ megabytes(model.size) }} MB</span>
                  </span>
                  <span class="row-hint">
                    @if (downloading(model)) {
                      {{ 'Downloading… {percent}%' | t: { percent: percent() } }}
                    } @else {
                      {{ model.description | t }}
                    }
                  </span>
                </span>
              </label>
              @if (downloading(model)) {
                <progress max="100" [value]="percent()"></progress>
                <button type="button" class="button small" (click)="store.cancelDownload()">
                  {{ 'Cancel' | t }}
                </button>
              } @else if (model.installed) {
                <button type="button" class="button small" (click)="remove(model)">
                  {{ 'Delete' | t }}
                </button>
              } @else {
                <button
                  type="button"
                  class="button small"
                  [disabled]="busy()"
                  (click)="download(model)"
                >
                  {{ 'Download' | t }}
                </button>
              }
            </div>
          }
          @if (store.download()?.failure; as failure) {
            @if (failure !== 'canceled') {
              <p class="failure">{{ failure }}</p>
            }
          }
          <div class="row">
            <span class="row-text">
              <span class="row-label">{{ 'Language' | t }}</span>
              <span class="row-hint">{{
                'Naming the language you speak makes short messages more accurate.' | t
              }}</span>
            </span>
            <app-select-menu
              [label]="'Language' | t"
              [options]="languages()"
              [value]="store.language()"
              (valueChange)="store.setLanguage($event)"
            />
          </div>
        }
      </div>
    </section>
  `,
  styleUrls: ['./settings-section.css', './settings-card.css'],
  styles: `
    .model {
      flex-direction: row;
      align-items: center;
      gap: var(--space-4);
      cursor: pointer;
    }
    .size {
      margin-left: var(--space-2);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 400;
    }
    progress {
      width: 120px;
      accent-color: var(--color-accent);
    }
    code {
      padding: 0 var(--space-2);
      border-radius: var(--radius-sm);
      background: var(--color-hover);
      font-family: var(--font-mono);
      user-select: text;
    }
    .failure-text {
      color: var(--color-danger);
      white-space: pre-wrap;
    }
    .failure {
      margin: 0;
      padding: var(--space-3) var(--space-6);
      color: var(--color-danger);
      font-size: var(--text-sm);
    }
  `,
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

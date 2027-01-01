import { Component, computed, DestroyRef, inject, input, output, signal } from '@angular/core';
import { DictationStore } from '@core/dictation/dictation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { VoiceRecorder } from '../voice-recorder';

/** A dictation stops by itself after this long, as Whisper reads it whole. */
const MAXIMUM_DICTATION_SECONDS = 300;

const SECOND_MILLISECONDS = 1000;

/**
 * The button that dictates a message: a first press listens, a second one
 * transcribes what was said. Shows nothing unless the settings or the place it
 * is in offer dictation, though one under way still ends.
 */
@Component({
  selector: 'app-chat-dictation-button',
  imports: [Icon, TranslatePipe],
  templateUrl: './chat-dictation-button.html',
  styleUrl: './chat-dictation-button.css',
})
export class ChatDictationButton {
  readonly disabled = input(false);
  /** Shows the button even when the settings turn dictation off, to turn it on. */
  readonly offered = input(false);
  /** What was said, to put where the cursor is. */
  readonly transcribed = output<string>();

  private readonly store = inject(DictationStore);
  private readonly toasts = inject(ToastStore);
  private readonly panels = inject(PanelsStore);
  private readonly recorder = new VoiceRecorder();
  /** Whether the settings offer dictation. */
  protected readonly enabled = this.store.enabled;
  protected readonly state = signal<'idle' | 'recording' | 'transcribing'>('idle');
  /** How loud the microphone is, from 0 to 1. */
  protected readonly level = signal(0);
  private readonly seconds = signal(0);
  private timer: ReturnType<typeof setInterval> | undefined;
  protected readonly elapsed = computed(() => {
    const seconds = this.seconds();
    return `${Math.floor(seconds / 60)}:${String(seconds % 60).padStart(2, '0')}`;
  });
  protected readonly label = computed(() =>
    this.state() === 'recording'
      ? 'Stop and transcribe'
      : this.state() === 'transcribing'
        ? 'Transcribing…'
        : 'Dictate',
  );

  constructor() {
    if (this.store.enabled()) {
      void this.store.refresh();
    }
    inject(DestroyRef).onDestroy(() => {
      clearInterval(this.timer);
      void this.recorder.cancel();
    });
  }

  /** Whether the microphone listens. */
  recording(): boolean {
    return this.state() === 'recording';
  }

  /** Stops listening and forgets what was said. */
  async cancel(): Promise<void> {
    clearInterval(this.timer);
    await this.recorder.cancel();
    this.level.set(0);
    this.state.set('idle');
  }

  /** Starts listening, or stops and transcribes what was said. */
  protected async toggle(): Promise<void> {
    if (this.state() === 'recording') {
      await this.finish();
      return;
    }
    if (this.state() !== 'idle' || !(await this.ready())) {
      return;
    }
    try {
      await this.recorder.start((level) => this.level.set(level));
    } catch (error) {
      if (error instanceof DOMException && error.name === 'NotAllowedError') {
        this.toasts.show(
          'The system does not let Overdrive use the microphone. Allow it in the privacy settings: on macOS, System Settings → Privacy & Security → Microphone.',
          'error',
        );
      } else {
        this.toasts.showFailure(error);
      }
      return;
    }
    this.state.set('recording');
    this.seconds.set(0);
    this.timer = setInterval(() => {
      this.seconds.update((seconds) => seconds + 1);
      if (this.seconds() >= MAXIMUM_DICTATION_SECONDS) {
        void this.finish();
      }
    }, SECOND_MILLISECONDS);
  }

  /** Whether dictation is on, with whisper.cpp and a model; says what is missing otherwise. */
  private async ready(): Promise<boolean> {
    if (!this.store.enabled()) {
      this.toasts.show('Voice dictation is off.', 'information', {
        label: 'Turn it on',
        run: () => this.store.setEnabled(true),
      });
      return false;
    }
    if (this.store.ready()) {
      return true;
    }
    await this.store.refresh().catch(() => undefined);
    if (this.store.ready()) {
      return true;
    }
    this.toasts.show(
      this.store.missing() === 'program'
        ? 'Voice dictation needs whisper.cpp. Install it in Settings → General.'
        : 'Voice dictation needs a model. Download one in Settings → General.',
      'information',
      { label: 'Open the settings', run: () => this.panels.openSettings('general') },
    );
    return false;
  }

  private async finish(): Promise<void> {
    clearInterval(this.timer);
    this.state.set('transcribing');
    this.level.set(0);
    try {
      const recording = await this.recorder.stop();
      const text = recording ? await this.store.transcribe(recording) : '';
      if (text) {
        this.transcribed.emit(text);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.state.set('idle');
    }
  }
}

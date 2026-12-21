import { Component, computed, effect, inject, input, signal, untracked } from '@angular/core';
import { UpdateStore } from '@core/updates/update-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { Icon } from '@shared/icon/icon';
import { formatBytes } from '@shared/inline-markdown';
import { KeyboardHint } from '@shared/keyboard-hint/keyboard-hint';
import { formatVersion } from '@shared/version-label';
import { ReleaseChanges } from '../release-changes/release-changes';
import { restartBlockers } from '../restart-blockers';

const PERCENT = 100;

/**
 * Asks before installing an update, shows what changed since the running
 * version, follows the download and offers the restart. Sessions that survive
 * the restart keep running through it. A restart never cuts the others, nor a
 * task being created: it waits for them, unless the user holds Shift.
 */
@Component({
  selector: 'app-update-dialog',
  imports: [TranslatePipe, DialogFrame, Icon, KeyboardHint, ReleaseChanges],
  host: {
    '(document:keydown)': 'shiftHeld.set($event.shiftKey)',
    '(document:keyup)': 'shiftHeld.set($event.shiftKey)',
    '(window:blur)': 'shiftHeld.set(false)',
  },
  templateUrl: './update-dialog.html',
  styleUrl: './update-dialog.css',
})
export class UpdateDialog {
  /** Scripts running outside of the workspaces, which a restart would stop. */
  readonly runningScripts = input(0);

  protected readonly updates = inject(UpdateStore);
  private readonly tasks = inject(TasksStore);
  private readonly i18n = inject(I18nStore);
  protected readonly shiftHeld = signal(false);

  protected readonly blockers = computed(() =>
    restartBlockers(
      this.tasks.tasks().map((task) => task.status),
      this.runningScripts(),
      this.updates.sessionsSurvive(),
    ),
  );
  /** How many things a restart would cut. */
  protected readonly blocking = computed(() => this.blockers().creating + this.blockers().sessions);
  protected readonly currentLabel = computed(() => formatVersion(this.updates.currentVersion()));
  protected readonly releaseLabel = computed(() => formatVersion(this.updates.release()?.version));
  protected readonly title = computed(() => {
    const values = { version: this.releaseLabel(), current: this.currentLabel() };
    switch (this.updates.phase()) {
      case 'checking':
        return this.i18n.t('Checking for updates…');
      case 'up-to-date':
        return this.i18n.t('overdrive is up to date');
      case 'check-failed':
        return this.i18n.t('Could not check for updates');
      case 'downloading':
        return this.i18n.t('Downloading overdrive {version}…', values);
      case 'installing':
        return this.i18n.t('Installing overdrive {version}…', values);
      case 'ready':
        return this.i18n.t('overdrive {version} is ready', values);
      case 'restarting':
        return this.i18n.t('Restarting…');
      case 'install-failed':
        return this.i18n.t('The update could not be installed');
      case 'available':
        return this.updates.release()?.older
          ? this.i18n.t('Go back to overdrive {version}?', values)
          : this.i18n.t('overdrive {version} is available', values);
      default:
        return this.i18n.t('overdrive {version} is available', values);
    }
  });
  protected readonly details = computed(() => {
    const release = this.updates.release();
    const parts = [this.i18n.t('You are running {version}', { version: this.currentLabel() })];
    if (release?.publishedAt) {
      const date = new Date(release.publishedAt).toLocaleDateString(this.i18n.language(), {
        dateStyle: 'medium',
      });
      parts.push(this.i18n.t('Released {date}', { date }));
    }
    if (release && release.size > 0 && !this.updates.installBlocker()) {
      parts.push(this.i18n.t('{size} to download', { size: formatBytes(release.size) }));
    }
    return parts.join(' · ');
  });
  protected readonly percent = computed(() => {
    const progress = this.updates.progress();
    if (!progress || progress.total <= 0) {
      return null;
    }
    return Math.min(PERCENT, Math.round((progress.written / progress.total) * PERCENT));
  });
  protected readonly changes = computed(() => this.updates.release()?.changes ?? []);

  constructor() {
    // Asked each time the restart is offered, as terminals come and go.
    effect(() => {
      if (this.updates.dialogOpen() && this.updates.phase() === 'ready') {
        untracked(() => void this.updates.checkSessionSurvival());
      }
    });
    // The restart the user deferred happens once nothing would be cut.
    effect(() => {
      if (
        this.updates.restartWhenIdle() &&
        this.updates.phase() === 'ready' &&
        this.blocking() === 0
      ) {
        untracked(() => void this.updates.restart());
      }
    });
  }

  /** Restarts now when nothing would be cut, or with Shift; otherwise later. */
  protected restart(): void {
    if (this.blocking() === 0 || this.shiftHeld()) {
      void this.updates.restart();
      return;
    }
    this.updates.restartWhenIdle.set(true);
    this.updates.closeDialog();
  }
}

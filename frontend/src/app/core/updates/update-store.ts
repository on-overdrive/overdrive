import { Injectable, computed, inject, signal } from '@angular/core';
import { Events } from '@wailsio/runtime';
import {
  Channel,
  Service as UpdatesService,
  type PublishedVersion,
  type Release,
  type Status,
} from '@backend/features/updates';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { I18nStore } from '@shared/i18n/i18n-store';
import { formatVersion } from '@shared/version-label';
import { openExternalUrl } from '@core/runtime/external-link';

/** Where the update flow stands, as the dialog and the status bar show it. */
export type UpdatePhase =
  | 'idle'
  | 'checking'
  | 'up-to-date'
  | 'available'
  | 'downloading'
  | 'installing'
  | 'ready'
  | 'restarting'
  | 'check-failed'
  | 'install-failed';

/** Bytes downloaded so far, and the total when the server announced it. */
export interface DownloadProgress {
  written: number;
  total: number;
}

/** Events the Wails updater emits while it installs an update. */
const UPDATER_EVENTS = {
  downloadStarted: 'wails:updater:download-started',
  downloadProgress: 'wails:updater:download-progress',
  verifying: 'wails:updater:verifying',
  installing: 'wails:updater:installing',
  ready: 'wails:updater:update-ready',
  error: 'wails:updater:error',
} as const;

/** Delay before the first silent check, so it never slows the start. */
const STARTUP_CHECK_DELAY_MILLISECONDS = 10_000;
/** Time between two silent checks while the application stays open. */
const CHECK_INTERVAL_MILLISECONDS = 6 * 60 * 60 * 1000;

const INSTALLING_PHASES: ReadonlySet<UpdatePhase> = new Set([
  'downloading',
  'installing',
  'ready',
  'restarting',
]);

/**
 * Drives application updates: a periodic check that finds a release and its
 * changes, an installation the user confirms, and the restart into the new
 * version, which can wait for what it would cut when the user asks it to.
 */
@Injectable({ providedIn: 'root' })
export class UpdateStore {
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  readonly currentVersion = signal('');
  readonly phase = signal<UpdatePhase>('idle');
  readonly release = signal<Release | null>(null);
  /** Why the update must be installed by hand; empty when it installs here. */
  readonly installBlocker = signal('');
  readonly progress = signal<DownloadProgress | null>(null);
  readonly error = signal<string | null>(null);
  readonly dialogOpen = signal(false);
  /** Whether the application looks for updates on its own. */
  readonly automaticChecks = signal(true);
  /** Days a release must have been published before it is offered. */
  readonly minimumReleaseAge = signal(0);
  /** The kind of releases offered: stable only, or development versions too. */
  readonly channel = signal<Channel>(Channel.ChannelStable);
  /** The restart waits until nothing would be cut. */
  readonly restartWhenIdle = signal(false);
  /** The running sessions keep running through the restart. */
  readonly sessionsSurvive = signal(false);
  /** The versions the user can install instead of the running one, newest first. */
  readonly versions = signal<PublishedVersion[]>([]);
  readonly versionsLoading = signal(false);

  /** A short label for the status bar while an update waits for the user. */
  readonly hint = computed(() => {
    switch (this.phase()) {
      case 'available':
        return 'Update available';
      case 'downloading':
      case 'installing':
        return 'Updating…';
      case 'ready':
        return this.restartWhenIdle() ? 'Restarting after the sessions' : 'Restart to update';
      case 'install-failed':
        return 'Update failed';
      default:
        return null;
    }
  });

  private started = false;
  private announcedVersion = '';

  /** Reads the version and the preference, then checks now and then. */
  start(): void {
    if (this.started || !inDesktopHost()) {
      return;
    }
    this.started = true;
    this.listenToUpdater();
    void UpdatesService.CurrentVersion()
      .then((version) => this.currentVersion.set(version))
      .catch(() => this.currentVersion.set(''));
    void UpdatesService.AutomaticChecks()
      .then((enabled) => this.automaticChecks.set(enabled))
      .catch(() => undefined);
    void UpdatesService.MinimumReleaseAge()
      .then((days) => this.minimumReleaseAge.set(days))
      .catch(() => undefined);
    void UpdatesService.Channel()
      .then((channel) => this.channel.set(channel))
      .catch(() => undefined);
    setTimeout(() => void this.checkQuietly(), STARTUP_CHECK_DELAY_MILLISECONDS);
    setInterval(() => void this.checkQuietly(), CHECK_INTERVAL_MILLISECONDS);
  }

  async setAutomaticChecks(enabled: boolean): Promise<void> {
    this.automaticChecks.set(enabled);
    try {
      await UpdatesService.SetAutomaticChecks(enabled);
    } catch (error) {
      this.automaticChecks.set(!enabled);
      this.toasts.showFailure(error);
    }
  }

  async setMinimumReleaseAge(days: number): Promise<void> {
    const previous = this.minimumReleaseAge();
    this.minimumReleaseAge.set(days);
    try {
      await UpdatesService.SetMinimumReleaseAge(days);
    } catch (error) {
      this.minimumReleaseAge.set(previous);
      this.toasts.showFailure(error);
    }
  }

  /** Changes the channel and looks at once for what it offers. */
  async setChannel(channel: Channel): Promise<void> {
    const previous = this.channel();
    if (channel === previous) {
      return;
    }
    this.channel.set(channel);
    try {
      await UpdatesService.SetChannel(channel);
    } catch (error) {
      this.channel.set(previous);
      this.toasts.showFailure(error);
      return;
    }
    if (this.versions().length > 0) {
      void this.loadVersions();
    }
    await this.checkChannel(channel);
  }

  /** Opens the dialog and looks for an update, unless one is under way. */
  async check(): Promise<void> {
    this.dialogOpen.set(true);
    if (INSTALLING_PHASES.has(this.phase())) {
      return;
    }
    this.phase.set('checking');
    this.error.set(null);
    try {
      this.apply(await UpdatesService.Check());
    } catch (error) {
      this.error.set(readFailure(error).message);
      this.phase.set('check-failed');
    }
  }

  /** Reads the published versions of the channel, for the user to pick one. */
  async loadVersions(): Promise<void> {
    if (this.versionsLoading()) {
      return;
    }
    this.versionsLoading.set(true);
    try {
      this.versions.set((await UpdatesService.Versions()) ?? []);
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.versionsLoading.set(false);
    }
  }

  /**
   * Opens the dialog on the version the user picked, older than the running
   * one or not, so they confirm before it is installed.
   */
  async chooseVersion(version: string): Promise<void> {
    this.dialogOpen.set(true);
    if (INSTALLING_PHASES.has(this.phase())) {
      return;
    }
    this.phase.set('checking');
    this.release.set(null);
    this.error.set(null);
    try {
      this.apply(await UpdatesService.CheckVersion(version));
    } catch (error) {
      this.error.set(readFailure(error).message);
      this.phase.set('check-failed');
    }
  }

  /** Downloads and stages the update the user confirmed; sessions keep running. */
  async install(): Promise<void> {
    const release = this.release();
    if (!release || this.installBlocker()) {
      return;
    }
    this.error.set(null);
    this.progress.set({ written: 0, total: release.size });
    this.phase.set('downloading');
    try {
      await UpdatesService.Install();
    } catch (error) {
      this.fail(error);
    }
  }

  async checkSessionSurvival(): Promise<void> {
    try {
      this.sessionsSurvive.set(await UpdatesService.SessionsSurviveRestart());
    } catch {
      // Unknown: the restart waits for the sessions, which is always safe.
      this.sessionsSurvive.set(false);
    }
  }

  /** Quits and starts the installed version. */
  async restart(): Promise<void> {
    this.restartWhenIdle.set(false);
    this.phase.set('restarting');
    try {
      await UpdatesService.Restart();
    } catch (error) {
      this.fail(error);
    }
  }

  /** Opens the release page, where the update can be downloaded by hand. */
  openReleasePage(): void {
    const url = this.release()?.url;
    if (url) {
      void openExternalUrl(url);
    }
  }

  openDialog(): void {
    this.dialogOpen.set(true);
  }

  /** Hides the dialog; a download in progress carries on. */
  closeDialog(): void {
    this.dialogOpen.set(false);
    const phase = this.phase();
    if (phase === 'checking' || phase === 'up-to-date' || phase === 'check-failed') {
      this.phase.set('idle');
    }
  }

  /**
   * Replaces the update on offer, which came from the previous channel, with
   * that of the new one. An installation under way carries on.
   */
  private async checkChannel(channel: Channel): Promise<void> {
    if (INSTALLING_PHASES.has(this.phase())) {
      return;
    }
    this.release.set(null);
    this.error.set(null);
    this.phase.set('checking');
    try {
      const status = await UpdatesService.Check();
      // The channel may have changed again meanwhile: its own check decides.
      if (this.channel() !== channel) {
        return;
      }
      this.apply(status);
      // Periodic checks only run while idle.
      if (this.phase() === 'up-to-date') {
        this.phase.set('idle');
      }
    } catch (error) {
      if (this.channel() === channel) {
        this.phase.set('idle');
        this.toasts.showFailure(error);
      }
    }
  }

  private async checkQuietly(): Promise<void> {
    if (!this.automaticChecks() || this.phase() !== 'idle') {
      return;
    }
    try {
      const version = this.currentVersion() || (await UpdatesService.CurrentVersion());
      if (!isReleaseVersion(version)) {
        return;
      }
      const status = await UpdatesService.Check();
      // A check the user started meanwhile has the last word.
      if (this.phase() === 'idle' && status.release) {
        this.apply(status);
        this.announce(status.release);
      }
    } catch {
      // A silent check stays silent: the user can still check by hand.
    }
  }

  /** Tells once per version that an update waits, without opening the dialog. */
  private announce(release: Release): void {
    if (release.version === this.announcedVersion) {
      return;
    }
    this.announcedVersion = release.version;
    this.toasts.show(
      this.i18n.t('overdrive {version} is available', { version: formatVersion(release.version) }),
      'information',
      { label: this.i18n.t("See what's new"), run: () => this.openDialog() },
    );
  }

  private apply(status: Status): void {
    this.currentVersion.set(status.currentVersion);
    this.release.set(status.release);
    this.installBlocker.set(status.installBlocker);
    this.phase.set(phaseOf(status));
  }

  private fail(error: unknown): void {
    this.restartWhenIdle.set(false);
    this.error.set(readFailure(error).message);
    this.phase.set('install-failed');
    this.dialogOpen.set(true);
  }

  private listenToUpdater(): void {
    Events.On(UPDATER_EVENTS.downloadStarted, () => this.phase.set('downloading'));
    Events.On(UPDATER_EVENTS.downloadProgress, (event) => {
      const progress = payloadOf<Partial<DownloadProgress>>(event.data);
      this.progress.set({ written: progress?.written ?? 0, total: progress?.total ?? 0 });
    });
    Events.On(UPDATER_EVENTS.verifying, () => this.phase.set('installing'));
    Events.On(UPDATER_EVENTS.installing, () => this.phase.set('installing'));
    Events.On(UPDATER_EVENTS.ready, () => this.phase.set('ready'));
    Events.On(UPDATER_EVENTS.error, (event) => {
      // Check failures come back from Check itself; only an installation
      // running in the background needs the event.
      if (this.phase() === 'downloading' || this.phase() === 'installing') {
        const info = payloadOf<{ message?: string }>(event.data);
        this.fail(info?.message ?? 'The update could not be installed.');
      }
    });
  }
}

/** Maps the updater state reported by Go to the phase the dialog renders. */
export function phaseOf(status: Status): UpdatePhase {
  switch (status.state) {
    case 'downloading':
      return 'downloading';
    case 'verifying':
    case 'installing':
      return 'installing';
    case 'ready':
      return 'ready';
    default:
      return status.release ? 'available' : 'up-to-date';
  }
}

/** Reports whether a version is a published release rather than "dev". */
export function isReleaseVersion(version: string): boolean {
  return /^v?\d+(\.\d+)*(-[0-9A-Za-z.-]+)?$/.test(version.trim());
}

/** Wails wraps the payload in an array when an event carries several. */
function payloadOf<T>(data: unknown): T | undefined {
  return (Array.isArray(data) ? data[0] : data) as T | undefined;
}

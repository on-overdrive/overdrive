import { Component, computed, effect, inject, signal, untracked } from '@angular/core';
import { Channel, type PublishedVersion } from '@backend/features/updates';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { UpdateStore } from '@core/updates/update-store';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { formatVersion } from '@shared/version-label';

/** Days a release waits before it is offered. */
const MINIMUM_AGES: SegmentOption<string>[] = [
  { value: '0', label: 'Right away' },
  { value: '1', label: '1 day' },
  { value: '3', label: '3 days' },
  { value: '7', label: '1 week' },
];

/** Where releases come from: the main branch, or the develop branch too. */
const CHANNELS: SegmentOption<Channel>[] = [
  { value: Channel.ChannelStable, label: 'Stable' },
  { value: Channel.ChannelDevelopment, label: 'Dev' },
];

/** The version running, its channel, the check for a newer one, and when it is offered. */
@Component({
  selector: 'app-update-settings-card',
  imports: [TranslatePipe, SegmentedControl, SelectMenu],
  templateUrl: './update-settings-card.html',
  styleUrls: ['../settings-card.css', './update-settings-card.css'],
})
export class UpdateSettingsCard {
  protected readonly updates = inject(UpdateStore);
  private readonly i18n = inject(I18nStore);
  /** The version picked in the list, empty until one is. */
  protected readonly chosenVersion = signal('');
  protected readonly versionOptions = computed<SelectMenuOption<string>[]>(() => {
    const placeholder = this.updates.versionsLoading()
      ? this.i18n.t('Loading…')
      : this.i18n.t('Choose a version');
    return [
      { value: '', label: placeholder, disabled: true },
      ...this.updates.versions().map((version) => ({
        value: version.version,
        label: this.versionLabel(version),
      })),
    ];
  });
  protected readonly minimumAges = MINIMUM_AGES;
  protected readonly channels = CHANNELS;
  protected readonly version = computed(() => formatVersion(this.updates.currentVersion()));
  protected readonly minimumAge = computed(() => String(this.updates.minimumReleaseAge()));
  protected readonly available = computed(() => this.updates.phase() === 'available');
  protected readonly latest = computed(() => formatVersion(this.updates.release()?.version ?? ''));

  /** Where the check stands, in a few words. */
  protected readonly status = computed(() => {
    switch (this.updates.phase()) {
      case 'checking':
        return 'Checking…';
      case 'up-to-date':
        return 'Up to date';
      case 'available':
        return '{version} is available';
      case 'downloading':
      case 'installing':
        return 'Updating…';
      case 'ready':
        return 'Restart to update';
      default:
        return 'An update never interrupts a session';
    }
  });

  constructor() {
    // Read once per run of the application, then on each change of channel.
    if (inDesktopHost() && this.updates.versions().length === 0) {
      void this.updates.loadVersions();
    }
    // A version of the channel left behind cannot be installed any more.
    effect(() => {
      const versions = this.updates.versions();
      const chosen = untracked(this.chosenVersion);
      if (chosen && !versions.some((version) => version.version === chosen)) {
        this.chosenVersion.set('');
      }
    });
  }

  /** The version and the day it was published, such as "v0.33.0 · Dec 12, 2026". */
  private versionLabel(version: PublishedVersion): string {
    const parts = [formatVersion(version.version)];
    if (version.publishedAt) {
      parts.push(
        new Date(version.publishedAt).toLocaleDateString(this.i18n.language(), {
          dateStyle: 'medium',
        }),
      );
    }
    return parts.join(' · ');
  }
}

import { Component, computed, inject } from '@angular/core';
import { Channel } from '@backend/features/updates';
import { UpdateStore } from '@core/updates/update-store';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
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
  imports: [TranslatePipe, SegmentedControl],
  templateUrl: './update-settings-card.html',
  styleUrl: '../settings-card.css',
  styles: `
    .row-hint.available {
      color: var(--color-accent);
    }
  `,
})
export class UpdateSettingsCard {
  protected readonly updates = inject(UpdateStore);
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
}

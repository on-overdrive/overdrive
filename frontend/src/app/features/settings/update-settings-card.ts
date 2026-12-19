import { Component, computed, inject } from '@angular/core';
import { Channel } from '@backend/features/updates';
import { UpdateStore } from '@core/updates/update-store';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control';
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
  template: `
    <section>
      <h3 class="card-title">{{ 'Updates' | t }}</h3>
      <div class="card">
        <div class="row">
          <span class="row-text">
            <span class="row-label">{{ 'overdrive {version}' | t: { version: version() } }}</span>
            <span class="row-hint" [class.available]="available()">{{
              status() | t: { version: latest() }
            }}</span>
          </span>
          @if (available()) {
            <button type="button" class="button small primary" (click)="updates.openDialog()">
              {{ "See what's new" | t }}
            </button>
          } @else {
            <button
              type="button"
              class="button small"
              [disabled]="updates.phase() === 'checking'"
              (click)="updates.check()"
            >
              {{ 'Check now' | t }}
            </button>
          }
        </div>
        <label class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Check for updates automatically' | t }}</span>
            <span class="row-hint">{{ 'Looks for a new version every few hours' | t }}</span>
          </span>
          <input
            type="checkbox"
            class="switch"
            [checked]="updates.automaticChecks()"
            (change)="updates.setAutomaticChecks($any($event.target).checked)"
          />
        </label>
        <div class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Update channel' | t }}</span>
            <span class="row-hint">{{
              'Dev offers the next version early, less tested. Back on Stable, you keep your version until a newer stable one is out.'
                | t
            }}</span>
          </span>
          <app-segmented-control
            [options]="channels"
            [value]="updates.channel()"
            (valueChange)="updates.setChannel($event)"
          />
        </div>
        <div class="row">
          <span class="row-text">
            <span class="row-label">{{ 'Wait before offering a release' | t }}</span>
            <span class="row-hint">{{
              'A release gets time to prove itself before it is offered' | t
            }}</span>
          </span>
          <app-segmented-control
            [options]="minimumAges"
            [value]="minimumAge()"
            (valueChange)="updates.setMinimumReleaseAge(+$event)"
          />
        </div>
      </div>
    </section>
  `,
  styleUrl: './settings-card.css',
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

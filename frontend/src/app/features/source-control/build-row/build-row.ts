import { Component, computed, input, output } from '@angular/core';
import type { Build } from '@backend/features/reviews';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { buildLook } from '@shared/review-states';
import { openExternalUrl } from '@core/runtime/external-link';

const PROVIDER_NAMES: Record<string, string> = {
  github: 'GitHub checks',
  gitlab: 'GitLab pipeline',
  jenkins: 'Jenkins',
  sonar: 'Sonar',
};

/** A build of the branch: its state, a link to it and, on Jenkins, a restart. */
@Component({
  selector: 'app-build-row',
  imports: [Icon, IconButton],
  templateUrl: './build-row.html',
  styleUrl: './build-row.css',
})
export class BuildRow {
  readonly build = input.required<Build>();
  readonly starting = input(false);
  readonly restarted = output<void>();
  protected readonly look = computed(() => {
    const { provider, status } = this.build();
    const look = buildLook(status);
    // A quality gate is analysed rather than built.
    return provider === 'sonar' && status === 'none'
      ? { ...look, icon: 'gauge' as const, label: 'Not analysed' }
      : look;
  });
  protected readonly providerName = computed(
    () => PROVIDER_NAMES[this.build().provider] ?? this.build().provider,
  );

  protected open(): void {
    void openExternalUrl(this.build().url);
  }
}

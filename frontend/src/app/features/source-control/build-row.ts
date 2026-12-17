import { Component, computed, input, output } from '@angular/core';
import type { Build } from '@backend/features/reviews';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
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
  template: `
    <app-icon [name]="look().icon" [size]="16" [style.color]="look().color" />
    <span class="text">
      <span class="name">{{ build().name || providerName() }}</span>
      <span class="summary">{{ look().label }} · {{ build().summary }}</span>
    </span>
    @if (build().canRestart) {
      <app-icon-button
        icon="play"
        label="Build again"
        [size]="14"
        [disabled]="starting()"
        (pressed)="restarted.emit()"
      />
    }
    @if (build().url) {
      <app-icon-button icon="external" label="Open the build" [size]="14" (pressed)="open()" />
    }
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      min-height: 32px;
    }
    .text {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-width: 0;
    }
    .name,
    .summary {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .name {
      color: var(--color-text-strong);
    }
    .summary {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
  `,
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

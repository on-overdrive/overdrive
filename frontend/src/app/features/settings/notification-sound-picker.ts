import { Component, inject, input, output } from '@angular/core';
import { NotificationSounds } from '@core/notifications/notification-sounds';
import { IconButton } from '@shared/icon-button';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';

/** The sound of a notification: a menu to choose it, and a way to hear it. */
@Component({
  selector: 'app-notification-sound-picker',
  imports: [IconButton, SelectMenu],
  template: `
    <app-icon-button
      icon="play"
      label="Play the sound"
      [disabled]="disabled() || !player.playable(sound())"
      (pressed)="player.play(sound())"
    />
    <app-select-menu
      [label]="label()"
      [options]="options()"
      [value]="sound()"
      [disabled]="disabled()"
      (valueChange)="chosen.emit($event)"
    />
  `,
  styles: `
    :host {
      display: flex;
      align-items: center;
      gap: var(--space-4);
    }
    app-select-menu {
      width: 160px;
    }
  `,
})
export class NotificationSoundPicker {
  readonly label = input.required<string>();
  readonly sound = input.required<string>();
  readonly options = input.required<SelectMenuOption<string>[]>();
  readonly disabled = input(false);
  readonly chosen = output<string>();
  protected readonly player = inject(NotificationSounds);
}

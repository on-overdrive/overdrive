import { Component, input, output } from '@angular/core';
import { Icon, type IconName } from '../icon/icon';
import { TranslatePipe } from '../i18n/translate-pipe';

/** A square button showing only an icon, labelled for assistive technology. */
@Component({
  selector: 'app-icon-button',
  imports: [TranslatePipe, Icon],
  templateUrl: './icon-button.html',
  styleUrl: './icon-button.css',
})
export class IconButton {
  readonly icon = input.required<IconName>();
  readonly label = input.required<string>();
  readonly size = input(16);
  readonly active = input(false);
  readonly disabled = input(false);
  readonly tone = input<'neutral' | 'danger'>('neutral');
  readonly pressed = output<MouseEvent>();
}

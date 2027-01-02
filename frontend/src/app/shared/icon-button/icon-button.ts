import { Component, input, output } from '@angular/core';
import { Icon, type IconName } from '../icon/icon';
import { TranslatePipe } from '../i18n/translate-pipe';
import { ShortcutPopupTrigger } from '../shortcut-popup-trigger';

/** A square button showing only an icon, labelled for assistive technology. */
@Component({
  selector: 'app-icon-button',
  imports: [TranslatePipe, Icon, ShortcutPopupTrigger],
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
  /** The command that does the same, whose shortcut shows on hover. */
  readonly command = input('');
  /** The key that does the same outside the commands, such as Escape. */
  readonly shortcut = input('');
  /** What the shortcut does, when the label does not say it. */
  readonly action = input('');
  readonly pressed = output<MouseEvent>();
}

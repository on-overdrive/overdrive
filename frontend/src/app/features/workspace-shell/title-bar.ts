import { Component, computed, inject } from '@angular/core';
import { onMacOS } from '@core/runtime/desktop-host';
import { ThemeStore } from '@core/theme/theme-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { IconButton } from '@shared/icon-button';
import { KeyboardHint } from '@shared/keyboard-hint';

/** The draggable top bar with the palette entry and the global toggles. */
@Component({
  selector: 'app-title-bar',
  imports: [IconButton, KeyboardHint],
  templateUrl: './title-bar.html',
  styleUrl: './title-bar.css',
  host: { '[class.mac]': 'mac' },
})
export class TitleBar {
  protected readonly panels = inject(PanelsStore);
  protected readonly themeStore = inject(ThemeStore);
  protected readonly mac = onMacOS();
  protected readonly appearanceIcon = computed(() => {
    const preference = this.themeStore.preference();
    return preference === 'system' ? 'monitor' : preference === 'dark' ? 'moon' : 'sun';
  });
}

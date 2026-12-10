import { Component, inject } from '@angular/core';
import { PluginInterfaceStore } from '@core/plugins/plugin-interface-store';
import { PluginFrame } from './plugin-frame';

/** The hidden frames running the background scripts of the enabled plugins. */
@Component({
  selector: 'app-plugin-background-frames',
  imports: [PluginFrame],
  template: `
    @for (source of plugins.backgrounds(); track source.key + source.url) {
      <app-plugin-frame [source]="source" />
    }
  `,
  styles: `
    :host {
      position: fixed;
      width: 0;
      height: 0;
      overflow: hidden;
      visibility: hidden;
      pointer-events: none;
    }
  `,
})
export class PluginBackgroundFrames {
  protected readonly plugins = inject(PluginInterfaceStore);
}

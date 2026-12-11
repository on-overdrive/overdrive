import {
  Component,
  computed,
  DestroyRef,
  type ElementRef,
  inject,
  input,
  viewChild,
  afterRenderEffect,
  untracked,
} from '@angular/core';
import { PluginHost } from '@core/plugins/plugin-host';
import type { PluginFrameSource } from '@core/plugins/plugin-interface-store';

/** What a frame shows once it has been cut off from the host. */
const BLANK_PAGE = 'about:blank';

/**
 * A sandboxed frame running code of a plugin. Without allow-same-origin the
 * frame gets an opaque origin: it cannot touch the application, and talks to
 * it only through the plugin host. The server adds the same sandbox to the
 * page itself, so that it holds even if the page is opened another way.
 *
 * The host knows a frame by its window, which stays the same when the frame
 * navigates. The page of the application only lets frames load its own
 * addresses, but a frame could still load another plugin, or another page,
 * and speak for its plugin. So the frame is loaded here rather than through a
 * binding: once the page asked for has loaded, any later load means the frame
 * navigated, and the frame is cut off from the host and emptied.
 */
@Component({
  selector: 'app-plugin-frame',
  template: `<iframe
    #frame
    sandbox="allow-scripts"
    referrerpolicy="no-referrer"
    [attr.title]="source().title"
    (load)="loaded()"
  ></iframe>`,
  styles: `
    :host {
      display: block;
    }
    iframe {
      display: block;
      width: 100%;
      height: 100%;
      border: none;
      background: transparent;
    }
  `,
})
export class PluginFrame {
  readonly source = input.required<PluginFrameSource>();
  private readonly frame = viewChild.required<ElementRef<HTMLIFrameElement>>('frame');
  private readonly host = inject(PluginHost);

  /**
   * The address alone, so that a new source object with the same address,
   * as every change of the plugins brings, does not reload the frame.
   */
  private readonly url = computed(() => this.source().url);

  private detach: (() => void) | undefined;
  private loadsSinceRequest = 0;

  constructor() {
    inject(DestroyRef).onDestroy(() => this.cutOff());
    afterRenderEffect(() => {
      const url = this.url();
      untracked(() => this.request(url));
    });
  }

  /** Loads the page of the plugin and attaches the frame to the host. */
  private request(url: string): void {
    const element = this.frame().nativeElement;
    this.cutOff();
    this.loadsSinceRequest = 0;
    // The address comes from the backend and points at the plugin files it serves.
    element.src = url;
    this.detach = this.host.attach(element, this.source());
  }

  /** Cuts the frame off once it loads anything but the page asked for. */
  protected loaded(): void {
    if (!this.detach) {
      return;
    }
    this.loadsSinceRequest += 1;
    if (this.loadsSinceRequest > 1) {
      console.warn(`${this.source().pluginName} navigated its frame; it was cut off.`);
      this.cutOff();
      this.frame().nativeElement.src = BLANK_PAGE;
    }
  }

  private cutOff(): void {
    this.detach?.();
    this.detach = undefined;
  }
}

import {
  Component,
  computed,
  DestroyRef,
  type ElementRef,
  inject,
  input,
  viewChild,
  afterNextRender,
} from '@angular/core';
import { DomSanitizer } from '@angular/platform-browser';
import { PluginHost } from '@core/plugins/plugin-host';
import type { PluginFrameSource } from '@core/plugins/plugin-interface-store';

/**
 * A sandboxed frame running code of a plugin. Without allow-same-origin the
 * frame gets an opaque origin: it cannot touch the application, and talks to
 * it only through the plugin host. The server adds the same sandbox to the
 * page itself, so that it holds even if the page is opened another way.
 */
@Component({
  selector: 'app-plugin-frame',
  template: `<iframe
    #frame
    sandbox="allow-scripts"
    referrerpolicy="no-referrer"
    [attr.title]="source().title"
    [src]="address()"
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
  private readonly sanitizer = inject(DomSanitizer);

  /**
   * The address alone, so that a new source object with the same address,
   * as every change of the plugins brings, does not reload the frame.
   */
  private readonly url = computed(() => this.source().url);

  /** The address comes from the backend and points at the plugin files it serves. */
  protected readonly address = computed(() =>
    this.sanitizer.bypassSecurityTrustResourceUrl(this.url()),
  );

  constructor() {
    const destroyReference = inject(DestroyRef);
    afterNextRender(() => {
      const detach = this.host.attach(this.frame().nativeElement, this.source());
      destroyReference.onDestroy(detach);
    });
  }
}

import { Component, DestroyRef, inject, signal } from '@angular/core';
import { Window } from '@wailsio/runtime';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/**
 * The minimise, maximise and close buttons of the frameless window on
 * Windows, drawn with the system icon font so they look native.
 */
@Component({
  selector: 'app-window-controls',
  imports: [TranslatePipe],
  templateUrl: './window-controls.html',
  styleUrl: './window-controls.css',
})
export class WindowControls {
  protected readonly maximised = signal(false);

  constructor() {
    const update = (): void => void this.readMaximised();
    update();
    window.addEventListener('resize', update);
    inject(DestroyRef).onDestroy(() => window.removeEventListener('resize', update));
  }

  protected minimise(): void {
    void Window.Minimise();
  }

  protected toggleMaximise(): void {
    void Window.ToggleMaximise();
  }

  protected close(): void {
    void Window.Close();
  }

  private async readMaximised(): Promise<void> {
    this.maximised.set(await Window.IsMaximised());
  }
}

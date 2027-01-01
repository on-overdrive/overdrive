import { Component, computed, inject, output, signal } from '@angular/core';
import { Service as PluginsService, type Description } from '@backend/features/plugins';
import { ToastStore } from '@core/notifications/toast-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Installs a plugin from the address of a git repository. */
@Component({
  selector: 'app-plugin-install-form',
  imports: [TranslatePipe],
  templateUrl: './plugin-install-form.html',
  styleUrl: './plugin-install-form.css',
})
export class PluginInstallForm {
  private readonly toasts = inject(ToastStore);
  readonly installed = output<Description[]>();
  protected readonly url = signal('');
  protected readonly reference = signal('');
  protected readonly installing = signal(false);
  protected readonly canInstall = computed(() => !this.installing() && this.url().trim() !== '');

  protected async install(): Promise<void> {
    if (!this.canInstall()) {
      return;
    }
    this.installing.set(true);
    try {
      const plugins = (await PluginsService.Install(this.url(), this.reference())) ?? [];
      this.url.set('');
      this.reference.set('');
      this.installed.emit(plugins);
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.installing.set(false);
    }
  }
}

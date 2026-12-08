import { Component, computed, inject, output, signal } from '@angular/core';
import { Service as PluginsService, type Description } from '@backend/features/plugins';
import { ToastStore } from '@core/notifications/toast-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Installs a plugin from the address of a git repository. */
@Component({
  selector: 'app-plugin-install-form',
  imports: [TranslatePipe],
  template: `
    <form (submit)="$event.preventDefault(); install()">
      <label class="field address">
        <span class="field-label">{{ 'Install from a git repository' | t }}</span>
        <input
          class="text-input monospace"
          placeholder="https://github.com/owner/plugin.git"
          spellcheck="false"
          [value]="url()"
          [disabled]="installing()"
          (input)="url.set($any($event.target).value)"
        />
      </label>
      <label class="field reference">
        <span class="field-label">{{ 'Branch or tag' | t }}</span>
        <input
          class="text-input monospace"
          [placeholder]="'default' | t"
          spellcheck="false"
          [value]="reference()"
          [disabled]="installing()"
          (input)="reference.set($any($event.target).value)"
        />
      </label>
      <button type="submit" class="button primary" [disabled]="!canInstall()">
        {{ (installing() ? 'Installing…' : 'Install') | t }}
      </button>
    </form>
    <p class="field-hint">
      {{
        'The repository holds a plugin.json at its root. git uses your credentials and SSH keys.'
          | t
      }}
    </p>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-3);
    }
    form {
      display: flex;
      align-items: flex-end;
      gap: var(--space-4);
    }
    .address {
      flex: 1;
      min-width: 0;
    }
    .reference {
      width: 140px;
    }
  `,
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

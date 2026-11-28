import { Component, computed, effect, inject, input, signal } from '@angular/core';
import { Browser } from '@wailsio/runtime';
import { ReviewsStore, type ReviewService } from '@core/integrations/reviews-store';
import { onMacOS } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';

/** What a connection form asks for, beyond the token every service needs. */
export interface ConnectionFields {
  service: ReviewService;
  siteLabel: string;
  sitePlaceholder: string;
  siteHint?: string;
  /** Whether the site may be left empty, as github.com needs none. */
  siteOptional: boolean;
  /** Whether the service asks for a user name next to the token. */
  withUser: boolean;
  tokenHint: string;
  /** The page of the service where a token is created, empty without a site. */
  tokenPage: (siteUrl: string) => string;
}

/** Connects GitHub, Gitea or Jenkins: a site, a token, then a test. */
@Component({
  selector: 'app-connection-form',
  templateUrl: './connection-form.html',
  styleUrl: './connection-form.css',
})
export class ConnectionForm {
  readonly fields = input.required<ConnectionFields>();
  /** The saved site and user, shown until the user changes them. */
  readonly savedSiteUrl = input('');
  readonly savedUser = input('');
  readonly hasToken = input(false);
  /** Whether there is a saved connection to forget. */
  readonly connected = input(false);

  private readonly reviews = inject(ReviewsStore);
  protected readonly siteUrl = signal('');
  protected readonly user = signal('');
  protected readonly token = signal('');
  protected readonly busy = signal(false);
  protected readonly status = signal<{ message: string; failed: boolean } | undefined>(undefined);
  protected readonly tokenStorage = onMacOS()
    ? 'Kept in the macOS Keychain.'
    : 'Kept in a file only you can read.';
  protected readonly canSave = computed(
    () =>
      (this.fields().siteOptional || this.siteUrl().trim() !== '') &&
      (!this.fields().withUser || this.user().trim() !== ''),
  );

  constructor() {
    effect(() => this.siteUrl.set(this.savedSiteUrl()));
    effect(() => this.user.set(this.savedUser()));
  }

  protected async saveAndTest(): Promise<void> {
    const service = this.fields().service;
    this.busy.set(true);
    this.status.set(undefined);
    try {
      await this.reviews.save({
        service,
        siteUrl: this.siteUrl().trim(),
        user: this.user().trim(),
        token: this.token(),
      });
      this.token.set('');
      const account = await this.reviews.testConnection(service);
      this.status.set({ message: `Connected as ${account}`, failed: false });
    } catch (error) {
      this.status.set({ message: readFailure(error).message, failed: true });
    } finally {
      this.busy.set(false);
    }
  }

  protected async disconnect(): Promise<void> {
    this.busy.set(true);
    try {
      await this.reviews.disconnect(this.fields().service);
      this.status.set(undefined);
    } catch (error) {
      this.status.set({ message: readFailure(error).message, failed: true });
    } finally {
      this.busy.set(false);
    }
  }

  protected openTokenPage(): void {
    const page = this.fields().tokenPage(this.siteUrl().trim().replace(/\/+$/, ''));
    if (page) {
      void Browser.OpenURL(page);
    } else {
      this.status.set({
        message: `Enter the ${this.fields().siteLabel.toLowerCase()} first`,
        failed: true,
      });
    }
  }
}

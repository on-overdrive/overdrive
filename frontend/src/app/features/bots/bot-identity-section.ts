import { Component, inject, signal } from '@angular/core';
import { BotAvatar } from '@shared/bot-avatar';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { BotAppearanceEditor } from './bot-appearance-editor';
import { BotSettingsDraft } from './bot-settings-draft';
import { BotSoul } from './bot-soul';

/** The name, the face and the soul.md of a bot. */
@Component({
  selector: 'app-bot-identity-section',
  imports: [TranslatePipe, BotAvatar, BotAppearanceEditor, BotSoul, Icon],
  template: `
    <div class="card">
      <div class="who">
        <app-bot-avatar [avatar]="draft.face()" [name]="draft.name() || 'Bot'" [size]="72" />
        <label class="field">
          <span class="field-label">{{ 'Name' | t }}</span>
          <input
            class="text-input"
            maxlength="40"
            placeholder="Atlas"
            [value]="draft.name()"
            (input)="draft.name.set($any($event.target).value)"
          />
        </label>
        <button
          type="button"
          class="button"
          [attr.aria-expanded]="customizing()"
          (click)="customizing.set(!customizing())"
        >
          <app-icon name="edit" [size]="14" />{{ 'Customize the face' | t }}
        </button>
      </div>
      @if (customizing()) {
        <div class="appearance">
          <app-bot-appearance-editor [(face)]="draft.face" [name]="draft.name() || 'Bot'" />
        </div>
      }
    </div>
    @if (draft.bot(); as bot) {
      <app-bot-soul [botId]="bot.id" />
    }
  `,
  styleUrl: './bot-settings-card.css',
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-7);
    }
    .who {
      display: flex;
      flex-wrap: wrap;
      align-items: flex-end;
      gap: var(--space-6);
      padding: var(--space-6);
    }
    .who app-bot-avatar {
      align-self: center;
    }
    .who .field {
      flex: 1 1 200px;
      min-width: 0;
    }
    .appearance {
      padding: var(--space-6);
      border-top: 1px solid var(--color-border);
    }
  `,
})
export class BotIdentitySection {
  protected readonly draft = inject(BotSettingsDraft);
  /** A new bot opens on its face, which the user chooses first. */
  protected readonly customizing = signal(false);
}

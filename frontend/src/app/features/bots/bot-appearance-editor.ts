import { Component, computed, inject, input, model } from '@angular/core';
import { BotAvatar } from '@shared/bot-avatar';
import {
  BOT_COLORS,
  BOT_MOTIONS,
  BOT_PARTS,
  BOT_TEMPERAMENTS,
  randomFace,
  type BotFace,
} from '@shared/bot-avatar-parts';
import { Icon } from '@shared/icon';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu';

/**
 * Chooses the face of a bot: its look at rest and at work on top, then its
 * temperament and each part with its choices drawn on the bot itself.
 */
@Component({
  selector: 'app-bot-appearance-editor',
  imports: [BotAvatar, Icon, SelectMenu, TranslatePipe],
  template: `
    <div class="stage">
      <figure>
        <app-bot-avatar [avatar]="face()" [name]="name()" [size]="64" />
        <figcaption>{{ 'Awake' | t }}</figcaption>
      </figure>
      <figure>
        <app-bot-avatar [avatar]="face()" [name]="name()" mood="working" [size]="64" />
        <figcaption>{{ 'At work' | t }}</figcaption>
      </figure>
      <button type="button" class="button small dice" (click)="face.set(randomFace())">
        <app-icon name="refresh" [size]="12" />{{ 'Another face' | t }}
      </button>
    </div>

    <div class="row">
      <span class="field-label">{{ 'Temperament' | t }}</span>
      <div class="choices" role="radiogroup" [attr.aria-label]="'Temperament' | t">
        @for (temperament of temperaments; track temperament.value) {
          <button
            type="button"
            role="radio"
            class="choice"
            [attr.aria-checked]="face().temperament === temperament.value"
            [attr.aria-label]="temperament.label | t"
            [title]="temperament.label | t"
            (click)="choose('temperament', temperament.value)"
          >
            <app-bot-avatar
              [avatar]="faceWith('temperament', temperament.value)"
              [name]="name()"
              [size]="28"
            />
          </button>
        }
      </div>
    </div>
    @for (part of parts; track part.key) {
      <div class="row">
        <span class="field-label">{{ part.label | t }}</span>
        <div class="choices" role="radiogroup" [attr.aria-label]="part.label | t">
          @for (choice of part.choices; track choice; let position = $index) {
            <button
              type="button"
              role="radio"
              class="choice"
              [attr.aria-checked]="face()[part.key] === choice"
              [attr.aria-label]="(part.label | t) + ' ' + (position + 1)"
              (click)="choose(part.key, choice)"
            >
              <app-bot-avatar [avatar]="faceWith(part.key, choice)" [name]="name()" [size]="28" />
            </button>
          }
        </div>
      </div>
    }
    <div class="row">
      <span class="field-label">{{ 'Color' | t }}</span>
      <div class="choices" role="radiogroup" [attr.aria-label]="'Color' | t">
        @for (color of colors; track color) {
          <button
            type="button"
            role="radio"
            class="swatch"
            [style.background]="color"
            [attr.aria-checked]="face().color === color"
            [attr.aria-label]="color"
            (click)="choose('color', color)"
          ></button>
        }
      </div>
    </div>
    <div class="row">
      <span class="field-label">{{ 'Animation at work' | t }}</span>
      <app-select-menu
        [label]="'Animation at work' | t"
        [options]="motionOptions()"
        [value]="face().motion"
        (valueChange)="choose('motion', $event)"
      />
    </div>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
    }
    .stage {
      position: relative;
      display: flex;
      justify-content: center;
      gap: var(--space-8);
      padding: var(--space-5);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-background);
    }
    figure {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: var(--space-4);
      margin: 0;
    }
    figcaption {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .dice {
      position: absolute;
      top: var(--space-4);
      inset-inline-end: var(--space-4);
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
    }
    .row {
      display: grid;
      grid-template-columns: 120px minmax(0, 1fr);
      align-items: center;
      gap: var(--space-5);
    }
    .choices {
      display: flex;
      flex-wrap: wrap;
      gap: var(--space-3);
    }
    .choice {
      display: grid;
      place-items: center;
      width: 38px;
      height: 38px;
      border: 1px solid transparent;
      border-radius: var(--radius-md);
      background: none;
      cursor: pointer;
    }
    .choice:hover {
      background: var(--color-hover);
    }
    .choice[aria-checked='true'] {
      border-color: var(--color-accent);
      background: var(--color-accent-soft);
    }
    .swatch {
      width: 24px;
      height: 24px;
      border: 2px solid transparent;
      border-radius: 50%;
      cursor: pointer;
    }
    .swatch[aria-checked='true'] {
      border-color: var(--color-text-strong);
      box-shadow: 0 0 0 2px var(--color-surface-raised) inset;
    }
  `,
})
export class BotAppearanceEditor {
  readonly face = model.required<BotFace>();
  readonly name = input.required<string>();

  private readonly i18n = inject(I18nStore);
  protected readonly temperaments = BOT_TEMPERAMENTS;
  protected readonly parts = BOT_PARTS;
  protected readonly colors = BOT_COLORS;
  protected readonly randomFace = randomFace;
  protected readonly motionOptions = computed<SelectMenuOption<string>[]>(() =>
    BOT_MOTIONS.map((motion) => ({ value: motion.value, label: this.i18n.t(motion.label) })),
  );

  protected choose(key: keyof BotFace, choice: string): void {
    this.face.set(this.faceWith(key, choice));
  }

  /** The face with another choice for one part. */
  protected faceWith(key: keyof BotFace, choice: string): BotFace {
    return { ...this.face(), [key]: choice };
  }
}

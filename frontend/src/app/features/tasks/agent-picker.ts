import { Component, input, model } from '@angular/core';
import type { Available } from '@backend/features/agents';
import { AgentIcon } from '@shared/agent-icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Chooses the agent of a new task among the known providers. */
@Component({
  selector: 'app-agent-picker',
  imports: [TranslatePipe, AgentIcon],
  template: `
    <fieldset>
      <legend class="field-label">{{ 'Agent' | t }}</legend>
      <div class="options">
        @for (provider of providers(); track provider.identifier) {
          <label
            [class.selected]="provider.identifier === value()"
            [class.missing]="!provider.installed"
          >
            <input
              type="radio"
              name="agent"
              [value]="provider.identifier"
              [checked]="provider.identifier === value()"
              [disabled]="!provider.installed"
              (change)="value.set(provider.identifier)"
            />
            <span class="name">
              <app-agent-icon [provider]="provider.identifier" [size]="14" />
              {{ provider.displayName }}
            </span>
            <span class="detail">{{
              provider.installed ? provider.executable : 'not installed'
            }}</span>
          </label>
        }
      </div>
    </fieldset>
  `,
  styles: `
    fieldset {
      margin: 0;
      padding: 0;
      border: none;
    }
    legend {
      margin-bottom: var(--space-3);
    }
    .options {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
      gap: var(--space-3);
    }
    label {
      display: flex;
      flex-direction: column;
      padding: var(--space-4) var(--space-5);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      cursor: pointer;
    }
    label.selected {
      border-color: var(--color-accent);
      background: var(--color-accent-soft);
    }
    label.missing {
      opacity: 0.5;
      cursor: default;
    }
    input {
      position: absolute;
      opacity: 0;
      pointer-events: none;
    }
    label:has(input:focus-visible) {
      outline: 2px solid var(--color-accent);
    }
    .name {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      color: var(--color-text-strong);
      font-weight: 600;
    }
    .detail {
      color: var(--color-text-subtle);
      font-family: var(--font-mono);
      font-size: var(--text-xs);
    }
  `,
})
export class AgentPicker {
  readonly providers = input.required<Available[]>();
  readonly value = model.required<string>();
}

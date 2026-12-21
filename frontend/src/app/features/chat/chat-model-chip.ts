import { Component, computed, inject, input, output, signal } from '@angular/core';
import { Service as AgentsService } from '@backend/features/agents';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { UsageStore } from '@core/workspace/usage-store';
import { AgentIcon } from '@shared/agent-icon';
import { Icon } from '@shared/icon';
import { friendlyModelName } from '@shared/model-names';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { EFFORT_LABELS } from './effort-labels';

/** The agent whose model the chat switches, by typing its /model command. */
const SWITCHABLE_PROVIDER = 'claude-code';

/** The effort levels of Claude Code, from the least to the most thinking. */
const EFFORT_LEVELS = ['low', 'medium', 'high', 'xhigh', 'max'] as const;

/** The models of each agent, read once for every chat. */
let catalogModels: Promise<Record<string, string[]>> | undefined;

function modelsByProvider(): Promise<Record<string, string[]>> {
  catalogModels ??= AgentsService.Catalogs().then((catalogs) =>
    Object.fromEntries(
      Object.entries(catalogs ?? {}).map(([provider, catalog]) => [
        provider,
        catalog?.models ?? [],
      ]),
    ),
  );
  return catalogModels;
}

/**
 * The model of the agent, and its effort, as the agent reports them. Claude
 * Code's model is switched from here, through its /model command.
 */
@Component({
  selector: 'app-chat-model-chip',
  imports: [AgentIcon, Icon, TranslatePipe],
  template: `
    <button
      type="button"
      class="chip"
      [disabled]="!switchable()"
      [attr.title]="(switchable() ? 'Switch the model' : 'The model of the agent') | t"
      (click)="openMenu($event)"
    >
      <app-agent-icon [provider]="provider()" [size]="14" />
      <span [attr.title]="model()">{{ modelName() || agentName() }}</span>
      @if (switchable()) {
        <app-icon name="chevronDown" [size]="11" />
      }
    </button>
    @if (effort(); as effort) {
      <button
        type="button"
        class="chip"
        [disabled]="!effortSwitchable()"
        [attr.title]="'Reasoning effort' | t"
        (click)="openEffortMenu($event)"
      >
        <app-icon name="gauge" [size]="14" />
        <span>{{ effortLabel(effort) | t }}</span>
        @if (effortSwitchable()) {
          <app-icon name="chevronDown" [size]="11" />
        }
      </button>
    }
  `,
  styles: `
    :host {
      display: contents;
    }
    .chip {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
      height: 28px;
      padding: 0 var(--space-3);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      white-space: nowrap;
      cursor: pointer;
    }
    .chip:hover:not(:disabled) {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    .chip:disabled {
      cursor: default;
    }
  `,
})
export class ChatModelChip {
  readonly taskId = input.required<string>();
  readonly terminalId = input.required<string>();
  readonly provider = input('');
  readonly agentName = input('');
  readonly running = input(false);
  /** A command to type into the agent, such as "/model opus". */
  readonly command = output<string>();

  private readonly usageStore = inject(UsageStore);
  private readonly menus = inject(ContextMenuStore);
  private readonly models = signal<string[]>([]);
  /** What this very agent reports, never another agent of the task. */
  protected readonly usage = computed(() => this.usageStore.byAgent()[this.terminalId()]);
  protected readonly model = computed(() => this.usage()?.model ?? '');
  /** A /model switch shows at once, before the status line reports it at the next turn. */
  protected readonly modelName = computed(() => this.usageStore.modelNameOf(this.terminalId()));
  /** The effort, reported only by a model that has one. */
  protected readonly effort = computed(() => this.usage()?.effort ?? '');
  protected readonly effortSwitchable = computed(
    () => this.running() && this.provider() === SWITCHABLE_PROVIDER,
  );
  protected readonly switchable = computed(
    () => this.running() && this.provider() === SWITCHABLE_PROVIDER && this.models().length > 0,
  );

  constructor() {
    if (inDesktopHost()) {
      void modelsByProvider().then((models) => this.models.set(models[SWITCHABLE_PROVIDER] ?? []));
    }
  }

  protected openMenu(event: MouseEvent): void {
    if (!this.switchable()) {
      return;
    }
    this.menus.openBelow(
      event,
      this.models().map((model) => ({
        label: friendlyModelName(model),
        hint: model,
        run: () => this.command.emit(`/model ${model}`),
      })),
    );
  }

  protected effortLabel(effort: string): string {
    return EFFORT_LABELS[effort] ?? effort;
  }

  /** Claude Code's /effort command sets the level, and keeps it for the model. */
  protected openEffortMenu(event: MouseEvent): void {
    if (!this.effortSwitchable()) {
      return;
    }
    this.menus.openBelow(
      event,
      EFFORT_LEVELS.map((level) => ({
        label: EFFORT_LABELS[level],
        icon: level === this.effort() ? 'check' : undefined,
        run: () => this.command.emit(`/effort ${level}`),
      })),
    );
  }
}

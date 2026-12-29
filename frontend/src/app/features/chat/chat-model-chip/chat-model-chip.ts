import { Component, computed, inject, input, output, signal } from '@angular/core';
import { Service as AgentsService } from '@backend/features/agents';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { UsageStore } from '@core/workspace/usage-store';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { Icon } from '@shared/icon/icon';
import { friendlyModelName } from '@shared/model-names';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { EFFORT_LABELS } from '@shared/effort-labels';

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
  templateUrl: './chat-model-chip.html',
  styleUrl: './chat-model-chip.css',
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
      { searchPlaceholder: 'Filter the models' },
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

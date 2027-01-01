import {
  Component,
  ElementRef,
  afterNextRender,
  computed,
  inject,
  input,
  output,
} from '@angular/core';
import type { Available, Catalog, ConfigurationFile, Options } from '@backend/features/agents';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { AgentUpdatesStore } from '@features/agent-updates/agent-updates-store';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { versionStatus } from '../agent-list-card/agent-list-card';
import { AgentOptionsCard } from '../agent-options-card/agent-options-card';
import { ClaudeAccountsCard } from '../claude-accounts-card/claude-accounts-card';

/** The agent whose settings hold the Claude accounts. */
const CLAUDE_CODE = 'claude-code';

/** The settings of one built-in agent: its version, how it starts, its accounts. */
@Component({
  selector: 'app-agent-detail',
  imports: [TranslatePipe, Icon, AgentOptionsCard, ClaudeAccountsCard],
  templateUrl: './agent-detail.html',
  styleUrls: ['../settings-card.css', './agent-detail.css'],
})
export class AgentDetail {
  readonly agent = input.required<Available>();
  readonly catalog = input.required<Catalog>();
  readonly options = input<Options | undefined>();
  readonly configurationFiles = input<ConfigurationFile[]>([]);
  readonly closed = output<void>();
  readonly configurationCreated = output<void>();

  protected readonly updates = inject(AgentUpdatesStore);
  protected readonly update = computed(() =>
    this.updates.updates().find((update) => update.identifier === this.agent().identifier),
  );
  private readonly agents = inject(AgentsStore);
  private readonly toasts = inject(ToastStore);
  protected readonly claudeCode = CLAUDE_CODE;
  protected readonly status = versionStatus;

  protected async setEnabled(enabled: boolean): Promise<void> {
    try {
      await this.agents.setEnabled(this.agent().identifier, enabled);
      // An agent turned on again has its version read; one turned off leaves the list.
      await this.updates.check();
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  constructor() {
    // The agent opens at its top, wherever the list was scrolled.
    const host = inject<ElementRef<HTMLElement>>(ElementRef);
    afterNextRender(() => host.nativeElement.scrollIntoView({ block: 'start' }));
  }
}

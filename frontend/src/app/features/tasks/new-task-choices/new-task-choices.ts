import { Component, computed, inject, model } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { ContextProfilesStore } from '@core/workspace/context-profiles-store';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The agent and the context profile of a new task, which rarely change: quiet choices in the footer. */
@Component({
  selector: 'app-new-task-choices',
  imports: [AgentIcon, Icon, TranslatePipe],
  templateUrl: './new-task-choices.html',
  styleUrl: './new-task-choices.css',
})
export class NewTaskChoices {
  readonly providerIdentifier = model.required<string>();
  readonly profileIdentifier = model.required<string>();
  protected readonly agents = inject(AgentsStore);
  protected readonly profiles = inject(ContextProfilesStore);
  private readonly contextMenu = inject(ContextMenuStore);

  protected readonly profileName = computed(
    () =>
      this.profiles.profiles().find((profile) => profile.identifier === this.profileIdentifier())
        ?.name ?? 'No profile',
  );

  protected chooseAgent(event: MouseEvent): void {
    this.contextMenu.openBelow(
      event,
      this.agents.usable().map((provider) => ({
        label: provider.displayName,
        icon: provider.identifier === this.providerIdentifier() ? 'check' : undefined,
        run: () => this.providerIdentifier.set(provider.identifier),
      })),
    );
  }

  protected chooseProfile(event: MouseEvent): void {
    const choose = (identifier: string) => () => this.profileIdentifier.set(identifier);
    this.contextMenu.openBelow(event, [
      {
        label: 'No profile',
        icon: this.profileIdentifier() === '' ? 'check' : undefined,
        run: choose(''),
      },
      ...this.profiles.profiles().map((profile) => ({
        label: profile.name,
        icon: profile.identifier === this.profileIdentifier() ? ('check' as const) : undefined,
        run: choose(profile.identifier),
      })),
    ]);
  }
}

import { inject, Injectable, signal } from '@angular/core';
import { Dialogs } from '@wailsio/runtime';
import { Service as AgentsService } from '@backend/features/agents';
import {
  BlueprintService,
  Owner,
  type BlueprintRepository,
  type Workflow,
} from '@backend/features/workflows';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { PromptStore } from '@core/dialogs/prompt-store';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { I18nStore } from '@shared/i18n/i18n-store';
import { blueprintFileName } from './blueprint-file-name';
import { FactoryStore } from './factory-store';

const BLUEPRINT_FILTER = { DisplayName: 'JSON', Pattern: '*.json' };

/** Shares workflows with others: as files, or through the git repositories of a team. */
@Injectable({ providedIn: 'root' })
export class BlueprintsStore {
  private readonly factory = inject(FactoryStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly prompts = inject(PromptStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  readonly repositories = signal<BlueprintRepository[]>([]);
  /** The repositories being read from their remote, by address. */
  readonly refreshing = signal<ReadonlySet<string>>(new Set());
  /** Why the last reading of a repository failed, by address. */
  readonly failures = signal<Readonly<Record<string, string>>>({});
  readonly connecting = signal(false);

  /** Shows the repositories as last read, then reads what changed since. */
  async load(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    try {
      this.repositories.set((await BlueprintService.Repositories()) ?? []);
    } catch (error) {
      this.toasts.showFailure(error);
      return;
    }
    await Promise.all(this.repositories().map((repository) => this.refresh(repository.url)));
  }

  async refresh(url: string): Promise<void> {
    if (this.refreshing().has(url)) {
      return;
    }
    this.refreshing.update((urls) => new Set([...urls, url]));
    try {
      const read = await BlueprintService.Refresh(url);
      this.repositories.update((repositories) =>
        repositories.map((repository) => (repository.url === url ? read : repository)),
      );
      this.fail(url, '');
    } catch (error) {
      // Offline, the workflows read before still show.
      this.fail(url, readFailure(error).message);
    } finally {
      this.refreshing.update((urls) => new Set([...urls].filter((other) => other !== url)));
    }
  }

  async connect(): Promise<void> {
    const url = await this.prompts.ask({
      title: this.i18n.t('Connect a git repository'),
      label: this.i18n.t('Address of the repository'),
      placeholder: 'git@github.com:company/workflows.git',
      confirmLabel: this.i18n.t('Connect'),
    });
    if (!url) {
      return;
    }
    this.connecting.set(true);
    try {
      const connected = await BlueprintService.Connect(url);
      this.repositories.update((repositories) => [...repositories, connected]);
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.connecting.set(false);
    }
  }

  async disconnect(url: string): Promise<void> {
    try {
      await BlueprintService.Disconnect(url);
      this.repositories.update((repositories) =>
        repositories.filter((repository) => repository.url !== url),
      );
      this.fail(url, '');
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  async exportWorkflow(workflow: Workflow): Promise<void> {
    try {
      const path = await Dialogs.SaveFile({
        Title: this.i18n.t('Export the workflow'),
        Filename: blueprintFileName(workflow.name),
        CanCreateDirectories: true,
        Filters: [BLUEPRINT_FILTER],
      });
      if (path) {
        await this.factory.whenSaved();
        await BlueprintService.Export(workflow.id, path);
        this.toasts.show(this.i18n.t('{name} is exported', { name: workflow.name }), 'success');
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  async importFile(): Promise<void> {
    try {
      const path = await Dialogs.OpenFile({
        Title: this.i18n.t('Import a workflow'),
        CanChooseFiles: true,
        CanChooseDirectories: false,
        Filters: [BLUEPRINT_FILTER],
      });
      if (path) {
        await this.add(await BlueprintService.Read(path));
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /**
   * Adds a copy of a shared workflow, open for the user to look at. Its agents
   * follow it by themselves: one that asks no permission needs an agreement.
   */
  async add(workflow: Workflow): Promise<void> {
    let stages: string[];
    try {
      stages = await this.unguardedStages(workflow);
    } catch (error) {
      this.toasts.showFailure(error);
      return;
    }
    const agreed =
      stages.length === 0 ||
      (await this.confirmations.ask({
        title: this.i18n.t('Add {name}?', { name: workflow.name }),
        message: this.i18n.t(
          'Its agents work without asking for permission in: {stages}. Add it only if you trust who wrote it.',
          { stages: stages.join(', ') },
        ),
        confirmLabel: this.i18n.t('Add the workflow'),
        tone: 'danger',
      }));
    if (agreed) {
      await this.factory.add(workflow, true);
    }
  }

  /** The stages whose agent runs in a mode its catalog calls dangerous. */
  private async unguardedStages(workflow: Workflow): Promise<string[]> {
    const chosen = (workflow.stages ?? []).filter(
      (stage) => stage.owner === Owner.OwnerAgent && !stage.final && stage.agent.mode,
    );
    if (chosen.length === 0) {
      return [];
    }
    const catalogs = (await AgentsService.Catalogs()) ?? {};
    return chosen
      .filter(({ agent }) => {
        const modes = catalogs[agent.providerIdentifier]?.modes ?? [];
        const known = modes.find((mode) => mode.identifier === agent.mode);
        // A mode unknown here may be dangerous too.
        return !known || known.dangerous;
      })
      .map((stage) => stage.name);
  }

  private fail(url: string, message: string): void {
    const { [url]: _, ...others } = this.failures();
    this.failures.set(message ? { ...others, [url]: message } : others);
  }
}

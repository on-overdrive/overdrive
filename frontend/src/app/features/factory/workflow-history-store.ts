import { computed, inject, Injectable, signal } from '@angular/core';
import {
  Service as WorkflowsService,
  type KeptWorkflow,
  type Workflow,
} from '@backend/features/workflows';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { I18nStore } from '@shared/i18n/i18n-store';
import { FactoryStore } from './factory-store';

/** The favorite workflows and those changed lately, open in the factory or closed. */
@Injectable({ providedIn: 'root' })
export class WorkflowHistoryStore {
  private readonly factory = inject(FactoryStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  private readonly kept = signal<KeptWorkflow[]>([]);
  readonly favorites = computed(() => this.kept().filter((kept) => kept.favorite));
  /** The last changed first, without the favorites, which show apart. */
  readonly recent = computed(() => this.kept().filter((kept) => !kept.favorite));

  async load(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    try {
      await this.factory.whenSaved();
      this.kept.set((await WorkflowsService.History()) ?? []);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  isFavorite(workflowId: string): boolean {
    return this.favorites().some((kept) => kept.workflow.id === workflowId);
  }

  async toggleFavorite(workflowId: string): Promise<void> {
    await this.change(() => WorkflowsService.SetFavorite(workflowId, !this.isFavorite(workflowId)));
  }

  /** Shows a workflow of the factory, or puts a closed one back in it. */
  async open(kept: KeptWorkflow): Promise<void> {
    if (kept.open) {
      this.factory.showWorkflow(kept.workflow.id);
    } else {
      await this.factory.reopen(kept.workflow.id);
    }
  }

  /** Deletes a closed workflow for good, once the user confirms. */
  async forget({ id, name }: Workflow): Promise<void> {
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Delete the workflow {name}?', { name }),
      message: 'This cannot be undone.',
      confirmLabel: 'Delete',
      tone: 'danger',
    });
    if (confirmed) {
      await this.change(() => WorkflowsService.Forget(id));
    }
  }

  private async change(write: () => Promise<void>): Promise<void> {
    try {
      await write();
    } catch (error) {
      this.toasts.showFailure(error);
    }
    await this.load();
  }
}

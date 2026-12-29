import { computed, inject, Injectable, signal } from '@angular/core';
import { AssistantService, type Exchange, type Workflow } from '@backend/features/workflows';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { FactoryStore } from './factory-store';
import { unguardedStages } from './unguarded-stages';
import { withInput } from './workflow-input';

/** What the agent answered about a workflow. */
export interface WorkflowAnswer {
  workflowId: string;
  explanation: string;
  /** The workflow before the agent changed it; undefined when it only replied. */
  before?: Workflow;
}

/** Changes the workflow on screen as the user asks the default agent to. */
@Injectable({ providedIn: 'root' })
export class WorkflowAssistantStore {
  private readonly factory = inject(FactoryStore);
  private readonly agents = inject(AgentsStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);

  readonly agentName = computed(() => this.agents.displayName(this.agents.defaultProvider()));
  readonly pending = signal(false);
  private readonly lastAnswer = signal<WorkflowAnswer | undefined>(undefined);
  /** The last answer, while the workflow it is about shows. */
  readonly answer = computed(() => {
    const answer = this.lastAnswer();
    return answer?.workflowId === this.factory.workflow()?.id ? answer : undefined;
  });
  /** What was asked of each workflow, for the next request to follow up on. */
  private readonly exchanges = new Map<string, Exchange[]>();
  private request: ReturnType<typeof AssistantService.Improve> | undefined;

  /** Reports whether the agent answered: the request can be sent again otherwise. */
  async ask(question: string): Promise<boolean> {
    const before = this.factory.workflow();
    if (!before || this.pending()) {
      return false;
    }
    this.pending.set(true);
    this.lastAnswer.set(undefined);
    const exchanges = this.exchanges.get(before.id) ?? [];
    const request = AssistantService.Improve({
      // With its input, even one the user never changed, for the agent to change it.
      workflow: withInput(before, {}),
      question,
      exchanges,
      providerIdentifier: this.agents.defaultProvider(),
    });
    this.request = request;
    try {
      const { explanation, workflow } = await request;
      if (this.request !== request || (workflow && !(await this.apply(before, workflow)))) {
        return false;
      }
      this.exchanges.set(before.id, [...exchanges, { question, explanation }]);
      this.lastAnswer.set({
        workflowId: before.id,
        explanation: explanation || this.i18n.t('The workflow is changed'),
        before: workflow ? before : undefined,
      });
      return true;
    } catch (error) {
      if (this.request === request) {
        this.toasts.showFailure(error);
      }
      return false;
    } finally {
      if (this.request === request) {
        this.request = undefined;
        this.pending.set(false);
      }
    }
  }

  stop(): void {
    const request = this.request;
    this.request = undefined;
    this.pending.set(false);
    void request?.cancel();
  }

  /** Puts the workflow back as it was before the last answer. */
  async undo(): Promise<void> {
    const before = this.lastAnswer()?.before;
    this.dismiss();
    if (before) {
      // The next request must not build on what is no longer there.
      this.exchanges.set(before.id, (this.exchanges.get(before.id) ?? []).slice(0, -1));
      await this.factory.restore(before);
    }
  }

  dismiss(): void {
    this.lastAnswer.set(undefined);
  }

  /** Applies a change, unless the user made another meanwhile or refuses it. */
  private async apply(before: Workflow, changed: Workflow): Promise<boolean> {
    const former = new Map((before.stages ?? []).map((stage) => [stage.id, stage.agent]));
    const unguarded = (await unguardedStages(changed)).filter(
      ({ id, agent }) => former.get(id)?.mode !== agent.mode,
    );
    const agreed =
      unguarded.length === 0 ||
      (await this.confirmations.ask({
        title: this.i18n.t('Change {name}?', { name: before.name }),
        message: this.i18n.t('Its agents would work without asking for permission in: {stages}.', {
          stages: unguarded.map((stage) => stage.name).join(', '),
        }),
        confirmLabel: this.i18n.t('Change the workflow'),
        tone: 'danger',
      }));
    if (!agreed) {
      return false;
    }
    const current = this.factory.workflows().find((workflow) => workflow.id === before.id);
    if (JSON.stringify(current) !== JSON.stringify(before)) {
      this.toasts.show(
        this.i18n.t('The workflow changed while the agent worked on it: ask again'),
        'warning',
      );
      return false;
    }
    await this.factory.replace(changed);
    return true;
  }
}

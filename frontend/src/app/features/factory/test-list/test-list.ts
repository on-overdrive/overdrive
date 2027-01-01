import { Component, computed, effect, inject, input, signal, untracked } from '@angular/core';
import { Owner, TestListState, TestResult } from '@backend/features/workflows';
import { AgentsStore } from '@core/workspace/agents-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { Icon } from '@shared/icon/icon';
import type { FactoryTask } from '../factory-task';
import { TestCaseForm } from '../test-case-form/test-case-form';
import { TestCase } from '../test-case/test-case';
import { TestListsStore, type TestWords } from '../test-lists-store';
import { TestReturns } from '../test-returns';

/** What the user tests of a task by hand, written by an agent that did not do the work. */
@Component({
  selector: 'app-test-list',
  imports: [TranslatePipe, Icon, IconButton, TestCase, TestCaseForm],
  templateUrl: './test-list.html',
  styleUrl: './test-list.css',
})
export class TestList {
  private readonly store = inject(TestListsStore);
  private readonly agents = inject(AgentsStore);
  private readonly returns = inject(TestReturns);

  readonly entry = input.required<FactoryTask>();

  protected readonly adding = signal(false);
  protected readonly taskId = computed(() => this.entry().task.id);
  private readonly list = computed(() => this.store.listOf(this.taskId()));
  protected readonly cases = computed(() => this.list()?.cases ?? []);
  protected readonly state = computed(() => this.list()?.state ?? TestListState.$zero);
  protected readonly states = TestListState;
  protected readonly problem = computed(() => this.list()?.problem ?? '');
  protected readonly nothingToTest = computed(() => this.list()?.nothingToTest ?? '');
  protected readonly writer = computed(() => this.agents.displayName(this.list()?.writer ?? ''));
  /** While an agent works on the task, what was tested only shows. */
  protected readonly editable = computed(
    () => this.entry().owner === Owner.OwnerHuman || this.entry().stage.final,
  );
  /** Whether the stage is one where the user tests. */
  private readonly asked = computed(
    () =>
      this.entry().owner === Owner.OwnerHuman &&
      this.entry().stage.owner === Owner.OwnerHuman &&
      !!this.entry().stage.testCases,
  );
  protected readonly writable = computed(
    () =>
      this.entry().owner === Owner.OwnerHuman &&
      !this.entry().stage.final &&
      ![TestListState.TestsWaiting, TestListState.TestsWriting].includes(this.state()),
  );
  protected readonly shown = computed(
    () =>
      this.list() !== undefined &&
      (this.asked() || this.cases().length > 0 || this.nothingToTest() !== ''),
  );
  protected readonly failing = computed(
    () => this.cases().filter(({ result }) => result === TestResult.TestFailed).length,
  );
  protected readonly checked = computed(() => this.cases().filter(({ result }) => result).length);
  /** The stage the failing cases go back to. */
  protected readonly back = computed(() =>
    this.failing() > 0 ? this.returns.stageOf(this.taskId()) : undefined,
  );
  protected readonly sending = this.returns.sending;

  constructor() {
    effect(() => {
      const taskId = this.taskId();
      untracked(() => {
        this.adding.set(false);
        void this.store.read(taskId);
      });
    });
  }

  protected write(): void {
    void this.store.write(this.taskId());
  }

  protected async add(words: TestWords): Promise<void> {
    if (await this.store.add(this.taskId(), words)) {
      this.adding.set(false);
    }
  }

  protected sendBack(): void {
    void this.returns.send(this.entry());
  }
}

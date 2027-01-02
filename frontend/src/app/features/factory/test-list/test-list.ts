import {
  Component,
  computed,
  DestroyRef,
  effect,
  inject,
  input,
  linkedSignal,
  signal,
  untracked,
} from '@angular/core';
import type { DiffChangedEvent } from '@backend/domain';
import { Owner, TestListState, TestResult } from '@backend/features/workflows';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { AgentsStore } from '@core/workspace/agents-store';
import { exactTime } from '@shared/exact-time';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { IconButton } from '@shared/icon-button/icon-button';
import { Icon } from '@shared/icon/icon';
import type { FactoryTask } from '../factory-task';
import { TestCaseForm } from '../test-case-form/test-case-form';
import { TestCase } from '../test-case/test-case';
import { TestListsStore, type TestWords } from '../test-lists-store';

/** An agent writes the cases, or will: there is nothing to ask. */
const UNWRITABLE: readonly TestListState[] = [
  TestListState.TestsWaiting,
  TestListState.TestsWriting,
  TestListState.TestsUnchanged,
];
/** How long a new try shows at least: it may fail before anybody sees it. */
const TRY_MILLISECONDS = 700;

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
  private readonly i18n = inject(I18nStore);

  readonly entry = input.required<FactoryTask>();

  /** Once the task is done, what passed is only to look back at. */
  protected readonly foldable = computed(() => this.entry().stage.final && !this.entry().tests);
  protected readonly open = linkedSignal(() => !this.foldable());
  protected readonly adding = signal(false);
  protected readonly taskId = computed(() => this.entry().task.id);
  protected readonly list = computed(() => this.store.listOf(this.taskId()));
  protected readonly cases = computed(() => this.list()?.cases ?? []);
  protected readonly state = computed(() => this.list()?.state ?? TestListState.$zero);
  protected readonly states = TestListState;
  protected readonly problem = computed(() => this.list()?.problem ?? '');
  protected readonly failedAt = computed(() => {
    const at = this.list()?.failedAt ?? '';
    // Kept since this version only.
    return Date.parse(at) > 0 ? exactTime(at, this.i18n.language(), 'medium') : '';
  });
  /** A try the user asked for, until it was seen. */
  protected readonly trying = signal(false);
  protected readonly writeLabel = computed(() => {
    if (this.trying()) {
      return 'Writing the cases…';
    }
    return this.state() === TestListState.$zero ? 'Write the cases' : 'Write the cases again';
  });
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
      !UNWRITABLE.includes(this.state()),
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

  constructor() {
    effect(() => {
      const taskId = this.taskId();
      untracked(() => {
        this.adding.set(false);
        void this.store.read(taskId);
      });
    });
    // No turn of an agent tells of the changes of the user: they made them in
    // Overdrive, or come back from where they did.
    const unchanged = computed(() =>
      this.state() === TestListState.TestsUnchanged ? this.taskId() : '',
    );
    const look = () => {
      if (unchanged()) {
        void this.store.lookForChanges(unchanged());
      }
    };
    effect(() => {
      unchanged();
      untracked(look);
    });
    window.addEventListener('focus', look);
    const stop = onRuntimeEvent<DiffChangedEvent>('diff:changed', ({ taskId }) => {
      if (taskId === unchanged()) {
        look();
      }
    });
    inject(DestroyRef).onDestroy(() => {
      window.removeEventListener('focus', look);
      stop();
    });
  }

  protected async write(): Promise<void> {
    if (this.trying()) {
      return;
    }
    this.trying.set(true);
    const seen = new Promise((resolve) => setTimeout(resolve, TRY_MILLISECONDS));
    await Promise.all([this.store.write(this.taskId()), seen]);
    this.trying.set(false);
  }

  protected async add(words: TestWords): Promise<void> {
    if (await this.store.add(this.taskId(), words)) {
      this.adding.set(false);
    }
  }
}

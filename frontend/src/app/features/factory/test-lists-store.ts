import { inject, Injectable, signal } from '@angular/core';
import type { WorkflowTestsChangedEvent } from '@backend/domain';
import {
  Service as WorkflowsService,
  TestService,
  type TestList,
  type TestProgress,
  type TestResult,
} from '@backend/features/workflows';
import { ToastStore } from '@core/notifications/toast-store';
import { encodeBase64 } from '@core/runtime/base64';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** What to do in a case, and what should happen. */
export interface TestWords {
  action: string;
  expected: string;
}

/** The cases the user tests of the tasks, and how far they are. */
@Injectable({ providedIn: 'root' })
export class TestListsStore {
  private readonly toasts = inject(ToastStore);

  readonly progress = signal<ReadonlyMap<string, TestProgress>>(new Map());
  /** The lists that were shown. */
  private readonly lists = signal<ReadonlyMap<string, TestList>>(new Map());
  /** The last change, for the next one to wait: they reach the backend in order. */
  private saving: Promise<unknown> = Promise.resolve();

  constructor() {
    if (inDesktopHost()) {
      void this.readProgress();
    }
    onRuntimeEvent<WorkflowTestsChangedEvent>('workflows:tests-changed', ({ taskId }) => {
      void this.readProgress();
      if (this.lists().has(taskId)) {
        void this.read(taskId);
      }
    });
  }

  listOf(taskId: string): TestList | undefined {
    return this.lists().get(taskId);
  }

  async read(taskId: string): Promise<void> {
    await this.attempt(async () => {
      const list = await TestService.Read(taskId);
      this.lists.update((lists) => new Map(lists).set(taskId, list));
    });
  }

  private async readProgress(): Promise<void> {
    await this.attempt(async () => {
      const progress = (await TestService.Progress()) ?? [];
      this.progress.set(new Map(progress.map((each) => [each.taskId, each])));
    });
  }

  /** Has an agent write the cases now. */
  write(taskId: string): Promise<boolean> {
    return this.change(taskId, () => TestService.Write(taskId));
  }

  /** Has the cases written once a branch without changes got some. */
  async lookForChanges(taskId: string): Promise<void> {
    await this.attempt(() => WorkflowsService.LookForChanges(taskId));
  }

  check(taskId: string, caseId: number, result: TestResult, note = ''): Promise<boolean> {
    return this.change(taskId, () => TestService.Check(taskId, caseId, result, note));
  }

  add(taskId: string, { action, expected }: TestWords): Promise<boolean> {
    return this.change(taskId, () => TestService.Add(taskId, action, expected));
  }

  edit(taskId: string, caseId: number, { action, expected }: TestWords): Promise<boolean> {
    return this.change(taskId, () => TestService.Edit(taskId, caseId, action, expected));
  }

  remove(taskId: string, caseId: number): Promise<boolean> {
    return this.change(taskId, () => TestService.Remove(taskId, caseId));
  }

  addScreenshot(taskId: string, caseId: number, file: File): Promise<boolean> {
    return this.change(taskId, async () =>
      TestService.AddScreenshot(taskId, caseId, {
        data: await encodeBase64(file),
        mediaType: file.type,
      }),
    );
  }

  removeScreenshot(taskId: string, caseId: number, name: string): Promise<boolean> {
    return this.change(taskId, () => TestService.RemoveScreenshot(taskId, caseId, name));
  }

  /** A screenshot as a source for an image; empty when it cannot be read. */
  async screenshot(taskId: string, name: string): Promise<string> {
    let source = '';
    await this.attempt(async () => {
      source = await TestService.Screenshot(taskId, name);
    });
    return source;
  }

  /** Resolves once the changes made so far reached the backend. */
  async whenSaved(): Promise<void> {
    await this.saving;
  }

  /** Reports whether the change is saved. */
  private change(taskId: string, save: () => Promise<void>): Promise<boolean> {
    const saved = this.saving.then(async () => {
      const done = await this.attempt(save);
      // What the user did and was refused goes back to what it was.
      await this.read(taskId);
      return done;
    });
    this.saving = saved;
    return saved;
  }

  private async attempt(call: () => Promise<void>): Promise<boolean> {
    try {
      await call();
      return true;
    } catch (error) {
      this.toasts.showFailure(error);
      return false;
    }
  }
}

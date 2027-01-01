import { Injectable, inject } from '@angular/core';
import { Clipboard } from '@wailsio/runtime';
import {
  ReferenceKind,
  Service as SourceControlService,
  type Commit,
  type CommitActionRequest,
} from '@backend/features/sourcecontrol';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { PromptStore } from '@core/dialogs/prompt-store';
import { WithoutHooks } from '@core/dialogs/without-hooks';
import { ToastStore } from '@core/notifications/toast-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { I18nStore } from '@shared/i18n/i18n-store';

const SHORT_HASH_LENGTH = 7;

/**
 * The right click menu of a commit of the graph: copy, check out, branch, tag,
 * merge, rebase, pick, revert.
 */
@Injectable({ providedIn: 'root' })
export class CommitMenu {
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly confirmations = inject(ConfirmationStore);
  private readonly prompts = inject(PromptStore);
  private readonly toasts = inject(ToastStore);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly i18n = inject(I18nStore);
  private readonly withoutHooks = inject(WithoutHooks);

  /** Opens the menu; changed runs after an action that moved the history. */
  open(event: MouseEvent, commit: Commit, worktreePath: string, changed: () => void): void {
    const short = commit.hash.slice(0, SHORT_HASH_LENGTH);
    const references = commit.references ?? [];
    const isHead = references.some(
      (reference) => reference.kind === ReferenceKind.ReferenceKindHead,
    );
    const request = { worktreePath, hash: commit.hash, name: '', withoutHooks: false };
    const act = (action: () => Promise<unknown>, success: string) => () =>
      void this.run(action, success, changed);

    const branches: MenuItem[] = references
      .filter((reference) => reference.kind === ReferenceKind.ReferenceKindBranch)
      .map((reference) => ({
        label: this.i18n.t('Check out {name}', { name: reference.name }),
        icon: 'branch',
        run: act(
          () => SourceControlService.CheckoutBranch(worktreePath, reference.name),
          this.i18n.t('Switched to {name}', { name: reference.name }),
        ),
      }));
    const tags: MenuItem[] = references
      .filter((reference) => reference.kind === ReferenceKind.ReferenceKindTag)
      .map((reference) => ({
        label: this.i18n.t('Delete tag {name}', { name: reference.name }),
        icon: 'trash',
        tone: 'danger',
        run: () => void this.deleteTag(worktreePath, reference.name, changed),
      }));

    // Merging or rebasing on a branch names it, in the merge commit too.
    const branch =
      references.find((reference) => reference.kind === ReferenceKind.ReferenceKindBranch) ??
      references.find((reference) => reference.kind === ReferenceKind.ReferenceKindRemote);
    const target = { ...request, name: branch?.name ?? '' };
    const targetLabel = branch?.name ?? short;

    this.contextMenu.openAt(event, [
      { label: 'Copy hash', hint: short, run: () => void this.copy(commit.hash) },
      { label: 'Copy subject', run: () => void this.copy(commit.subject) },
      {},
      ...branches,
      {
        label: 'Check out this commit',
        icon: 'branch',
        disabled: isHead,
        run: () => void this.checkoutDetached(request, short, changed),
      },
      {
        label: 'Create a branch here…',
        icon: 'branch',
        run: () => void this.create('branch', request, changed),
      },
      { label: 'Create a tag here…', run: () => void this.create('tag', request, changed) },
      ...tags,
      {},
      {
        label: this.i18n.t('Merge {target} into this branch…', { target: targetLabel }),
        icon: 'merged',
        disabled: isHead,
        run: () => void this.integrate('merge', target, targetLabel, changed),
      },
      {
        label: this.i18n.t('Rebase this branch onto {target}…', { target: targetLabel }),
        icon: 'branch',
        disabled: isHead,
        run: () => void this.integrate('rebase', target, targetLabel, changed),
      },
      {
        label: 'Cherry-pick onto this branch',
        icon: 'check',
        disabled: isHead,
        run: act(
          () => SourceControlService.CherryPick(request),
          this.i18n.t('Picked {commit}', { commit: short }),
        ),
      },
      {
        label: 'Revert this commit…',
        icon: 'discard',
        run: () => void this.revert(request, short, changed),
      },
    ]);
  }

  private async checkoutDetached(
    request: CommitActionRequest,
    short: string,
    changed: () => void,
  ): Promise<void> {
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Check out {commit}?', { commit: short }),
      message:
        'The worktree leaves its branch for a detached HEAD: new commits belong to no branch until you create one.',
      confirmLabel: 'Check out',
      tone: 'primary',
    });
    if (confirmed) {
      await this.run(
        () => SourceControlService.CheckoutCommit(request),
        this.i18n.t('Checked out {commit}', { commit: short }),
        changed,
      );
    }
  }

  private async create(
    kind: 'branch' | 'tag',
    request: CommitActionRequest,
    changed: () => void,
  ): Promise<void> {
    const name = await this.prompts.ask({
      title: kind === 'branch' ? 'Create a branch' : 'Create a tag',
      label: kind === 'branch' ? 'Branch name' : 'Tag name',
      placeholder: kind === 'branch' ? 'feature/login' : 'v1.2.0',
      confirmLabel: 'Create',
    });
    if (!name) {
      return;
    }
    const named = { ...request, name };
    await this.run(
      () =>
        kind === 'branch'
          ? SourceControlService.CreateBranch(named)
          : SourceControlService.CreateTag(named),
      this.i18n.t(kind === 'branch' ? 'Created branch {name}' : 'Created tag {name}', { name }),
      changed,
    );
  }

  private async integrate(
    kind: 'merge' | 'rebase',
    request: CommitActionRequest,
    target: string,
    changed: () => void,
  ): Promise<void> {
    const merge = kind === 'merge';
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t(merge ? 'Merge {target}?' : 'Rebase onto {target}?', { target }),
      message: merge
        ? 'Its commits join the branch of the worktree, with a merge commit unless the branch can simply move forward. On a conflict, the merge is undone.'
        : 'The commits of the branch of the worktree are replayed on top of it, which rewrites them: a pushed branch then needs a force push. On a conflict, the rebase is undone.',
      confirmLabel: merge ? 'Merge' : 'Rebase',
      tone: 'primary',
    });
    const integrate = (chosen: CommitActionRequest) =>
      merge ? SourceControlService.Merge(chosen) : SourceControlService.Rebase(chosen);
    if (confirmed) {
      await this.run(
        () =>
          this.withoutHooks.offer(
            kind,
            () => integrate(request),
            () => integrate({ ...request, withoutHooks: true }),
          ),
        this.i18n.t(merge ? 'Merged {target}' : 'Rebased onto {target}', { target }),
        changed,
      );
    }
  }

  private async deleteTag(worktreePath: string, name: string, changed: () => void): Promise<void> {
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Delete tag {name}?', { name }),
      message: 'The tag is removed from this repository; a pushed tag stays on the remote',
      confirmLabel: 'Delete',
      tone: 'danger',
    });
    if (confirmed) {
      await this.run(
        () => SourceControlService.DeleteTag(worktreePath, name),
        this.i18n.t('Deleted {name}', { name }),
        changed,
      );
    }
  }

  private async revert(
    request: CommitActionRequest,
    short: string,
    changed: () => void,
  ): Promise<void> {
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Revert {commit}?', { commit: short }),
      message: 'A new commit undoes its changes on the branch of the worktree',
      confirmLabel: 'Revert',
      tone: 'primary',
    });
    if (confirmed) {
      await this.run(
        () => SourceControlService.Revert(request),
        this.i18n.t('Reverted {commit}', { commit: short }),
        changed,
      );
    }
  }

  private async copy(text: string): Promise<void> {
    try {
      await Clipboard.SetText(text);
      this.toasts.show('Copied', 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  private async run(
    action: () => Promise<unknown>,
    success: string,
    changed: () => void,
  ): Promise<void> {
    try {
      await action();
      this.toasts.show(success, 'success');
    } catch (error) {
      this.toasts.showFailure(error);
    }
    changed();
    void this.changes.refresh();
  }
}

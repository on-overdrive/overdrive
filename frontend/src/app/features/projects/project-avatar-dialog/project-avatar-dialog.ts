import { Component, computed, inject, signal } from '@angular/core';
import { ToastStore } from '@core/notifications/toast-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { defaultAvatarColor, defaultAvatarLetter } from '@shared/avatar-colors';
import { ColorSwatches } from '@shared/color-swatches/color-swatches';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ShortcutPopupTrigger } from '@shared/shortcut-popup-trigger';

const MAXIMUM_LETTERS = 2;

/** Chooses the color and the letters of a project avatar. */
@Component({
  selector: 'app-project-avatar-dialog',
  imports: [TranslatePipe, ColorSwatches, DialogFrame, ProjectAvatar, ShortcutPopupTrigger],
  templateUrl: './project-avatar-dialog.html',
  styleUrl: './project-avatar-dialog.css',
})
export class ProjectAvatarDialog {
  private readonly selection = inject(SelectionStore);
  private readonly projects = inject(ProjectsStore);
  private readonly toasts = inject(ToastStore);

  protected readonly maximumLetters = MAXIMUM_LETTERS;
  protected readonly project = computed(() =>
    this.projects.find(this.selection.projectIdForAvatar() ?? ''),
  );
  protected readonly color = signal(
    this.project()?.avatarColor || defaultAvatarColor(this.project()?.name ?? ''),
  );
  protected readonly letter = signal(
    this.project()?.avatarLetter || defaultAvatarLetter(this.project()?.name ?? ''),
  );
  protected readonly saving = signal(false);

  protected setLetter(value: string): void {
    this.letter.set([...value.trim()].slice(0, MAXIMUM_LETTERS).join(''));
  }

  protected reset(): void {
    const name = this.project()?.name ?? '';
    this.color.set(defaultAvatarColor(name));
    this.letter.set(defaultAvatarLetter(name));
  }

  protected async save(): Promise<void> {
    const project = this.project();
    if (!project) {
      return;
    }
    this.saving.set(true);
    // Values equal to the defaults are stored empty, so the avatar keeps
    // following the name.
    const color = this.color() === defaultAvatarColor(project.name) ? '' : this.color();
    const letter = this.letter() === defaultAvatarLetter(project.name) ? '' : this.letter();
    try {
      await this.projects.setAvatar(project.id, color, letter);
      this.close();
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.saving.set(false);
    }
  }

  protected close(): void {
    this.selection.projectIdForAvatar.set(undefined);
  }
}

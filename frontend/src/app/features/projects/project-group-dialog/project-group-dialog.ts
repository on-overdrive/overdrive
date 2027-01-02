import { Component, computed, inject, signal } from '@angular/core';
import { readFailure } from '@core/runtime/failure';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { defaultAvatarColor } from '@shared/avatar-colors';
import { ColorSwatches } from '@shared/color-swatches/color-swatches';
import { Autofocus } from '@shared/autofocus';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ShortcutPopupTrigger } from '@shared/shortcut-popup-trigger';

/** Creates a project group, or changes the name and the color of one. */
@Component({
  selector: 'app-project-group-dialog',
  imports: [TranslatePipe, ColorSwatches, DialogFrame, Autofocus, ShortcutPopupTrigger],
  templateUrl: './project-group-dialog.html',
  styleUrl: './project-group-dialog.css',
})
export class ProjectGroupDialog {
  private readonly selection = inject(SelectionStore);
  private readonly projects = inject(ProjectsStore);
  private readonly request = this.selection.groupDialog();

  protected readonly group = this.projects.findGroup(this.request?.groupId ?? '');
  protected readonly name = signal(this.group?.name ?? '');
  /** The color picked; empty while the color follows the name. */
  private readonly pickedColor = signal(this.group?.color ?? '');
  protected readonly color = computed(() => this.pickedColor() || defaultAvatarColor(this.name()));
  protected readonly saving = signal(false);
  protected readonly failure = signal('');

  protected pickColor(color: string): void {
    this.pickedColor.set(color);
  }

  protected async save(): Promise<void> {
    const name = this.name().trim();
    this.saving.set(true);
    this.failure.set('');
    try {
      await this.persist(name);
      this.close();
    } catch (error) {
      this.failure.set(readFailure(error).message);
    } finally {
      this.saving.set(false);
    }
  }

  protected close(): void {
    this.selection.groupDialog.set(undefined);
  }

  private async persist(name: string): Promise<void> {
    if (this.group) {
      await this.projects.updateGroup(this.group.id, name, this.pickedColor());
      return;
    }
    const created = await this.projects.createGroup(name, this.pickedColor());
    if (this.request?.projectId) {
      await this.projects.place(created.id, this.request.projectId, 'before');
      await this.projects.place(this.request.projectId, created.id, 'into');
    }
  }
}

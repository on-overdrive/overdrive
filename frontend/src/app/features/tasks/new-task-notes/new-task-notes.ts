import { Component, model, signal } from '@angular/core';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** The notes a new task gives its agent, behind a button until asked for. */
@Component({
  selector: 'app-new-task-notes',
  imports: [Icon, TranslatePipe],
  templateUrl: './new-task-notes.html',
  styleUrl: './new-task-notes.css',
})
export class NewTaskNotes {
  readonly notes = model('');
  protected readonly shown = signal(false);
}

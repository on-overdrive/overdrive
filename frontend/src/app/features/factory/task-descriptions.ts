import { Injectable, signal } from '@angular/core';

/** Whether the task on screen has a description, and whether the user writes it. */
@Injectable({ providedIn: 'root' })
export class TaskDescriptions {
  readonly written = signal(false);
  readonly editing = signal(false);
}

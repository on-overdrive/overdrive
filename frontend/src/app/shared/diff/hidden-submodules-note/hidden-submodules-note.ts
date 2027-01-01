import { Component } from '@angular/core';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Tells that the edits inside the submodules are left out of the changes. */
@Component({
  selector: 'app-hidden-submodules-note',
  imports: [TranslatePipe],
  template: `{{
    'Edits inside submodules are not shown: an agent ran in a sandbox in this project, and reading them could run its code outside of it.'
      | t
  }}`,
  styleUrl: './hidden-submodules-note.css',
})
export class HiddenSubmodulesNote {}

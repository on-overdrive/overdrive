import { Component, input, model } from '@angular/core';
import type { Available } from '@backend/features/agents';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Chooses the agent of a new task among the known providers. */
@Component({
  selector: 'app-agent-picker',
  imports: [TranslatePipe, AgentIcon],
  templateUrl: './agent-picker.html',
  styleUrl: './agent-picker.css',
})
export class AgentPicker {
  readonly providers = input.required<Available[]>();
  readonly value = model.required<string>();
}

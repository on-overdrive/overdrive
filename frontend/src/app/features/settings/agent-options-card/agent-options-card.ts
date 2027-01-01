import {
  Component,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
} from '@angular/core';
import {
  Service as AgentsService,
  type Available,
  type Catalog,
  type ConfigurationFile,
  type Options,
} from '@backend/features/agents';
import { ToastStore } from '@core/notifications/toast-store';
import { SandboxSettingStore } from '@core/workspace/sandbox-setting-store';
import { AgentIcon } from '@shared/agent-icon/agent-icon';
import { Combobox } from '@shared/combobox/combobox';
import { modelOptions } from '@shared/combobox/model-options';
import { AgentConfigurationFiles } from '../agent-configuration-files/agent-configuration-files';
import { AgentSandboxOption } from '../agent-sandbox-option/agent-sandbox-option';
import { AgentWorkOptions, type WorkChoices } from '../agent-work-options/agent-work-options';
import { FlagInput } from '../flag-input/flag-input';
import { SandboxGrantList } from '../sandbox-grant-list/sandbox-grant-list';
import { TranslatePipe } from '@shared/i18n/translate-pipe';

/** Pause after the last change before the options are saved. */
const SAVE_DELAY_MILLISECONDS = 500;

/** How one built-in agent starts: its mode, its model and more flags. */
@Component({
  selector: 'app-agent-options-card',
  imports: [
    TranslatePipe,
    AgentIcon,
    AgentConfigurationFiles,
    AgentSandboxOption,
    AgentWorkOptions,
    Combobox,
    FlagInput,
    SandboxGrantList,
  ],
  templateUrl: './agent-options-card.html',
  styleUrl: './agent-options-card.css',
  host: { '[class.missing]': '!agent().installed' },
})
export class AgentOptionsCard {
  readonly agent = input.required<Available>();
  readonly catalog = input.required<Catalog>();
  readonly options = input<Options | undefined>();
  /** The agent's own configuration files, opened in an editor. */
  readonly configurationFiles = input<ConfigurationFile[]>([]);
  readonly configurationCreated = output<void>();

  private readonly toasts = inject(ToastStore);
  private readonly sandboxSetting = inject(SandboxSettingStore);
  protected readonly mode = signal('');
  protected readonly model = signal('');
  protected readonly extraArguments = signal('');
  protected readonly sandboxed = signal(false);
  protected readonly work = signal<WorkChoices>({});
  protected readonly saved = signal(false);
  private timer: ReturnType<typeof setTimeout> | undefined;

  protected readonly modes = computed(() => this.catalog().modes ?? []);
  protected readonly models = computed(() => modelOptions(this.catalog().models));
  /** The command the agent starts with, as the user would type it. */
  protected readonly preview = computed(() => {
    const catalog = this.catalog();
    const mode = this.modes().find((candidate) => candidate.identifier === this.mode());
    const model = this.model().trim();
    return [
      this.agent().executable,
      ...(mode?.arguments ?? []),
      ...(model && catalog.modelFlag ? [catalog.modelFlag, model] : []),
      this.extraArguments().trim(),
    ]
      .filter((part) => part !== '')
      .join(' ');
  });

  constructor() {
    // The saved options fill the card once they arrive.
    effect(() => {
      const options = this.options();
      untracked(() => {
        this.mode.set(options?.mode || this.modes()[0]?.identifier || '');
        this.model.set(options?.model ?? '');
        this.extraArguments.set(options?.extraArguments ?? '');
        this.sandboxed.set(options?.sandboxed ?? false);
        this.work.set(options?.work ?? {});
      });
    });
  }

  protected chooseMode(identifier: string): void {
    this.mode.set(identifier);
    this.scheduleSave();
  }

  protected changeModel(model: string): void {
    this.model.set(model);
    this.scheduleSave();
  }

  protected changeExtraArguments(line: string): void {
    this.extraArguments.set(line);
    this.scheduleSave();
  }

  protected changeSandboxed(sandboxed: boolean): void {
    this.sandboxed.set(sandboxed);
    this.scheduleSave();
  }

  protected changeWork(work: WorkChoices): void {
    this.work.set(work);
    this.scheduleSave();
  }

  private scheduleSave(): void {
    this.saved.set(false);
    clearTimeout(this.timer);
    this.timer = setTimeout(() => void this.save(), SAVE_DELAY_MILLISECONDS);
  }

  private async save(): Promise<void> {
    const sandboxed = this.sandboxed();
    try {
      await AgentsService.SaveOptions(this.agent().identifier, {
        mode: this.mode(),
        model: this.model(),
        extraArguments: this.extraArguments(),
        sandboxed,
        work: this.work(),
      });
      this.sandboxSetting.record(this.agent().identifier, sandboxed);
      this.saved.set(true);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

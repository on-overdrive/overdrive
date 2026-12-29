import { Component, computed, inject, input, signal } from '@angular/core';
import { Entry, Owner, type Stage } from '@backend/features/workflows';
import { DeleteButton } from '@shared/delete-button/delete-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon, type IconName } from '@shared/icon/icon';
import { SegmentedControl, type SegmentOption } from '@shared/segmented-control/segmented-control';
import { SelectMenu, type SelectMenuOption } from '@shared/select-menu/select-menu';
import { FactoryStore } from '../factory-store';
import { StageAgent } from '../stage-agent/stage-agent';
import { StageGuards } from '../stage-guards/stage-guards';
import { StageInstruction } from '../stage-instruction/stage-instruction';
import { StageLinks } from '../stage-links/stage-links';
import { stageIcon } from '../stage-icon';
import { withoutStage, withStageChanges, type StageChanges } from '../workflow-edits';

/** Who works in a stage, or nobody where the work ends. */
type StageRole = 'agent' | 'human' | 'end';

const ROLE_CHANGES: Record<StageRole, StageChanges> = {
  agent: { owner: Owner.OwnerAgent, final: false },
  human: { owner: Owner.OwnerHuman, final: false },
  end: { owner: Owner.OwnerAgent, final: true },
};

const ENTRY_LABELS: [Entry, string][] = [
  [Entry.EntryManual, 'Only when you move them'],
  [Entry.EntryCreated, 'When a task is created'],
  [Entry.EntryPullRequestOpened, 'When the pull request opens'],
  [Entry.EntryPullRequestMerged, 'When the pull request is merged'],
];

/** The icons offered for a stage. */
const STAGE_ICONS: IconName[] = [
  'stage',
  'code',
  'plan',
  'approval',
  'show',
  'bug',
  'wrench',
  'test',
  'search',
  'edit',
  'terminal',
  'branch',
  'pullRequest',
  'factory',
  'flag',
];

/** Changes the chosen stage of the workflow on screen; each change is saved at once. */
@Component({
  selector: 'app-stage-editor',
  imports: [
    DeleteButton,
    TranslatePipe,
    Icon,
    SegmentedControl,
    SelectMenu,
    StageAgent,
    StageGuards,
    StageInstruction,
    StageLinks,
  ],
  templateUrl: './stage-editor.html',
  styleUrl: './stage-editor.css',
})
export class StageEditor {
  protected readonly store = inject(FactoryStore);
  private readonly i18n = inject(I18nStore);
  readonly stage = input.required<Stage>();

  protected readonly icons = STAGE_ICONS;
  protected readonly iconOf = stageIcon;
  protected readonly choosingIcon = signal(false);
  protected readonly roles: SegmentOption<StageRole>[] = [
    { value: 'agent', label: 'Agent', icon: 'agent' },
    { value: 'human', label: 'You', icon: 'user' },
    { value: 'end', label: 'End', icon: 'flag' },
  ];
  protected readonly role = computed<StageRole>(() => {
    if (this.stage().final) {
      return 'end';
    }
    return this.stage().owner === Owner.OwnerHuman ? 'human' : 'agent';
  });
  protected readonly entries = computed<SelectMenuOption<Entry>[]>(() =>
    ENTRY_LABELS.map(([value, label]) => ({ value, label: this.i18n.t(label) })),
  );
  protected readonly alone = computed(() => (this.store.workflow()?.stages ?? []).length < 2);

  protected change(changes: StageChanges): void {
    const { id } = this.stage();
    void this.store.edit((workflow) => withStageChanges(workflow, id, changes));
  }

  protected chooseIcon(icon: IconName): void {
    this.choosingIcon.set(false);
    this.change({ icon });
  }

  protected changeRole(role: StageRole): void {
    this.change(ROLE_CHANGES[role]);
  }

  /** A name is required: an empty one gives the previous one back. */
  protected renameStage(field: HTMLInputElement): void {
    const name = field.value.trim();
    field.value = name || this.stage().name;
    if (name) {
      this.change({ name });
    }
  }

  protected remove(): void {
    const { id } = this.stage();
    void this.store.edit((workflow) => withoutStage(workflow, id));
  }
}

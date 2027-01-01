import {
  Component,
  computed,
  ElementRef,
  inject,
  input,
  output,
  signal,
  viewChild,
} from '@angular/core';
import type { Stage } from '@backend/features/workflows';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { FactoryStore } from '../factory-store';
import { stageIcon } from '../stage-icon';
import {
  matchingStages,
  mentionedStages,
  stageTrigger,
  type StageTrigger,
} from '../stage-mentions';
import { withNewLink } from '../workflow-edits';

/** What the agent of a stage has to do; an @ mentions another stage. */
@Component({
  selector: 'app-stage-instruction',
  imports: [TranslatePipe, Icon],
  templateUrl: './stage-instruction.html',
  styleUrl: './stage-instruction.css',
})
export class StageInstruction {
  private readonly store = inject(FactoryStore);
  readonly stage = input.required<Stage>();
  readonly changed = output<string>();

  private readonly field = viewChild.required<ElementRef<HTMLTextAreaElement>>('field');
  private readonly trigger = signal<StageTrigger | undefined>(undefined);
  protected readonly highlighted = signal(0);
  protected readonly iconOf = stageIcon;

  private readonly others = computed(() =>
    (this.store.workflow()?.stages ?? []).filter((stage) => stage.id !== this.stage().id),
  );
  protected readonly suggestions = computed(() => {
    const trigger = this.trigger();
    return trigger ? matchingStages(this.others(), trigger.query) : [];
  });
  /** The stages mentioned that no link leads to: the agent cannot send a task there. */
  protected readonly unlinked = computed(() => {
    const links = this.store.workflow()?.links ?? [];
    return mentionedStages(this.stage().instruction, this.others()).filter(
      (stage) =>
        !links.some((link) => link.fromStageId === this.stage().id && link.toStageId === stage.id),
    );
  });

  protected follow(): void {
    const field = this.field().nativeElement;
    this.trigger.set(stageTrigger(field.value, field.selectionStart));
    this.highlighted.set(0);
  }

  protected close(): void {
    this.trigger.set(undefined);
  }

  protected save(): void {
    this.close();
    const text = this.field().nativeElement.value.trim();
    if (text !== this.stage().instruction) {
      this.changed.emit(text);
    }
  }

  protected press(event: KeyboardEvent): void {
    const { length } = this.suggestions();
    if (length === 0 || event.isComposing) {
      return;
    }
    switch (event.key) {
      case 'ArrowDown':
        this.highlighted.update((position) => (position + 1) % length);
        break;
      case 'ArrowUp':
        this.highlighted.update((position) => (position - 1 + length) % length);
        break;
      case 'Enter':
      case 'Tab':
        this.mention(this.suggestions()[this.highlighted()]);
        break;
      case 'Escape':
        this.close();
        break;
      default:
        return;
    }
    event.preventDefault();
    // The key is for the list, not for a shortcut of the window.
    event.stopPropagation();
  }

  protected mention(stage: Stage): void {
    const trigger = this.trigger();
    if (trigger) {
      const field = this.field().nativeElement;
      field.setRangeText(`@${stage.name} `, trigger.start, field.selectionStart, 'end');
      this.close();
    }
  }

  protected link(stage: Stage): void {
    const { id } = this.stage();
    void this.store.edit((workflow) => withNewLink(workflow, id, stage.id));
  }
}

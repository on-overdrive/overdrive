import {
  afterRenderEffect,
  Component,
  DestroyRef,
  ElementRef,
  inject,
  input,
  model,
  signal,
  viewChild,
} from '@angular/core';
import type { TaskStatus } from '@backend/domain';
import { Icon, type IconName } from '../icon/icon';
import { I18nStore } from '../i18n/i18n-store';
import { TranslatePipe } from '../i18n/translate-pipe';
import { ShortcutPopupTrigger } from '../shortcut-popup-trigger';

/** An option of a segmented control. */
export interface SegmentOption<Value extends string> {
  value: Value;
  label: string;
  icon?: IconName;
  /** The command that chooses it, whose shortcut shows on hover. */
  command?: string;
  /** A dot on the icon, for what calls the user there, told by its label. */
  dot?: { status: TaskStatus; label: string };
}

/** Where the thumb sits, under the chosen option. */
interface ThumbPosition {
  left: number;
  width: number;
}

/**
 * A compact group of mutually exclusive buttons. A thumb under the chosen
 * option slides to the next one, unless the animations are off.
 */
@Component({
  selector: 'app-segmented-control',
  imports: [TranslatePipe, Icon, ShortcutPopupTrigger],
  templateUrl: './segmented-control.html',
  styleUrl: './segmented-control.css',
})
export class SegmentedControl<Value extends string> {
  readonly options = input.required<SegmentOption<Value>[]>();
  readonly value = model.required<Value>();
  /** Only the chosen option shows its label; the others show their icon. */
  readonly compact = input(false);

  private readonly i18n = inject(I18nStore);
  private readonly group = viewChild.required<ElementRef<HTMLElement>>('group');
  protected readonly thumb = signal<ThumbPosition | undefined>(undefined);
  /** Whether the thumb slides: not on its first placement. */
  protected readonly moving = signal(false);

  constructor() {
    // Measured after each render: the chosen option, its label and the
    // translations change the widths.
    afterRenderEffect(() => {
      this.value();
      this.options();
      this.compact();
      this.place();
    });
    if (typeof ResizeObserver === 'undefined') {
      return;
    }
    const observer = new ResizeObserver(() => this.place());
    afterRenderEffect(() => observer.observe(this.group().nativeElement));
    inject(DestroyRef).onDestroy(() => observer.disconnect());
  }

  protected name(option: SegmentOption<Value>): string {
    const label = this.i18n.t(option.label);
    return option.dot ? `${label}: ${this.i18n.t(option.dot.label)}` : label;
  }

  private place(): void {
    const chosen = this.group().nativeElement.querySelector<HTMLElement>('[aria-checked="true"]');
    if (!chosen || chosen.offsetWidth === 0) {
      this.thumb.set(undefined);
      return;
    }
    const position = { left: chosen.offsetLeft, width: chosen.offsetWidth };
    const current = this.thumb();
    if (current?.left === position.left && current.width === position.width) {
      return;
    }
    if (current && !this.moving()) {
      this.moving.set(true);
    }
    this.thumb.set(position);
  }
}

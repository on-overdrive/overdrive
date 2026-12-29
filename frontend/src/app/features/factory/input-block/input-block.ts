import {
  Component,
  computed,
  DestroyRef,
  effect,
  inject,
  input,
  output,
  untracked,
} from '@angular/core';
import { InputSource } from '@backend/features/workflows';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { IssueTrackersStore } from '@core/integrations/issue-trackers-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { ARROW_STEPS, type Point } from '../graph-geometry';
import { NewTasks } from '../new-tasks';
import { ReadyIssuesStore } from '../ready-issues-store';
import { TRACKER_SOURCES, trackerOfSource } from '../workflow-input';

/** How often the ready issues are read again while the factory shows. */
const REFRESH_INTERVAL_MILLISECONDS = 5 * 60 * 1000;

/** Where the tasks of a workflow come from: written by hand, or an issue of a connected tracker. */
@Component({
  selector: 'app-input-block',
  imports: [TranslatePipe, Icon],
  templateUrl: './input-block.html',
  styleUrl: './input-block.css',
  host: { '(pointerdown)': 'grabbed.emit($event)', '[class.ready]': 'readyCount() > 0' },
})
export class InputBlock {
  private readonly trackers = inject(IssueTrackersStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly newTasks = inject(NewTasks);
  private readonly readyIssues = inject(ReadyIssuesStore);
  private readonly panels = inject(PanelsStore);
  private readonly i18n = inject(I18nStore);

  readonly source = input.required<InputSource>();
  readonly grabbed = output<PointerEvent>();
  readonly sourceChosen = output<InputSource>();
  readonly nudged = output<Point>();
  /** Asks for the ways to add a project, when there is none to work in. */
  readonly projectWanted = output<MouseEvent>();

  /** The tracker chosen, connected or not: the workflow may come from someone else. */
  private readonly chosen = computed(() => trackerOfSource(this.source()));
  /** The tracker to pick an issue of; without it, tasks are written by hand. */
  private readonly tracker = computed(() =>
    this.trackers.trackers().find((tracker) => tracker === this.chosen()),
  );
  private readonly withoutProject = computed(() => this.newTasks.projects().length === 0);
  protected readonly sourceLabel = computed(() => {
    const chosen = this.chosen();
    if (!chosen) {
      return this.i18n.t('Manual');
    }
    const tracker = this.trackers.nameOf(chosen);
    return this.tracker() ? tracker : this.i18n.t('{tracker}, not connected', { tracker });
  });
  /** How many issues of the tracker wait to be started. */
  protected readonly readyCount = computed(() =>
    this.tracker() && !this.withoutProject() ? this.readyIssues.waiting().length : 0,
  );
  protected readonly actionIcon = computed(() =>
    this.tracker() && !this.withoutProject() ? 'play' : 'plus',
  );
  protected readonly actionLabel = computed(() => {
    if (this.withoutProject()) {
      return this.i18n.t('Add a project');
    }
    const tracker = this.tracker();
    if (this.readyCount() > 0) {
      return this.i18n.t('Ready to start: {count}', { count: this.readyCount() });
    }
    return tracker
      ? this.i18n.t('Pick a {tracker} issue', { tracker: this.trackers.nameOf(tracker) })
      : this.i18n.t('New task');
  });

  constructor() {
    effect(() => {
      this.tracker();
      untracked(() => void this.readyIssues.refresh());
    });
    const timer = setInterval(() => void this.readyIssues.refresh(), REFRESH_INTERVAL_MILLISECONDS);
    inject(DestroyRef).onDestroy(() => clearInterval(timer));
  }

  protected chooseSource(event: MouseEvent): void {
    const choice = (label: string, source: InputSource): MenuItem => ({
      label,
      icon: source === this.source() ? 'check' : undefined,
      run: () => this.sourceChosen.emit(source),
    });
    const connected = this.trackers.trackers();
    this.contextMenu.openBelow(event, [
      choice('Manual', InputSource.InputManual),
      ...connected.map((tracker) =>
        choice(this.trackers.nameOf(tracker), TRACKER_SOURCES[tracker]),
      ),
      ...(connected.length === 0
        ? [
            {},
            {
              label: 'Connect Jira or Linear…',
              icon: 'settings' as const,
              run: () => this.panels.openSettings('issues'),
            },
          ]
        : []),
    ]);
  }

  protected createTask(event: MouseEvent): void {
    if (this.withoutProject()) {
      this.projectWanted.emit(event);
      return;
    }
    if (this.tracker()) {
      this.readyIssues.offer();
      return;
    }
    this.newTasks.startFrom(event, this.newTasks.inputStage());
  }

  protected nudge(event: KeyboardEvent): void {
    const step = ARROW_STEPS[event.key];
    if (step) {
      event.preventDefault();
      this.nudged.emit(step);
    }
  }
}

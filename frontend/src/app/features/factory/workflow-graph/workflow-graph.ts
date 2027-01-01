import { Component, computed, inject, output, signal } from '@angular/core';
import type { Input, Link, Stage } from '@backend/features/workflows';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import { entryStage, type FactoryTask } from '../factory-task';
import { FactoryMenus } from '../factory-menus';
import { FactoryStore } from '../factory-store';
import {
  drawLinks,
  drawPulledLink,
  movedBy,
  placesOf,
  STAGE_HEIGHT,
  STAGE_WIDTH,
  stageAt,
  stageBox,
  type Point,
} from '../graph-geometry';
import { GraphControls } from '../graph-controls/graph-controls';
import { GraphView } from '../graph-view';
import { INPUT_ID, inputBox, inputOf, withInput } from '../workflow-input';
import { InputBlock } from '../input-block/input-block';
import { TaskMark } from '../task-mark/task-mark';
import { withNewLink } from '../workflow-edits';
import { WorkflowStage } from '../workflow-stage/workflow-stage';

/** How far the pointer goes before a press becomes a drag, in pixels. */
const DRAG_THRESHOLD = 5;

/** How much a pixel of the wheel changes the scale. */
const WHEEL_SCALE_SPEED = 0.01;
const MIDDLE_BUTTON = 1;

/** A pinch on a trackpad as WebKit tells it, with the scale since its start. */
type PinchEvent = MouseEvent & { scale: number };

/** What the pointer took: a stage or the input to place, a task to put in a stage, or a link to pull from one. */
interface Held {
  stage?: Stage;
  input?: Input;
  entry?: FactoryTask;
  linkedFrom?: Stage;
}

/** What the pointer drags; the graph when it holds nothing. */
interface Drag extends Held {
  pointerId: number;
  start: Point;
  /** Where the graph was when the pointer took it. */
  origin: Point;
  /** The place of the graph the pointer took. */
  place: Point;
}

/**
 * The graph of the workflow on screen: its stages and tasks are moved by
 * dragging them, stages are linked from their handles, and the graph itself
 * moves by its background or with the wheel.
 */
@Component({
  selector: 'app-workflow-graph',
  imports: [TranslatePipe, Icon, GraphControls, InputBlock, WorkflowStage, TaskMark],
  templateUrl: './workflow-graph.html',
  styleUrl: './workflow-graph.css',
  host: {
    '[class.dragging]': 'dragging()',
    '[style.--graph-x.px]': 'view.viewport().x',
    '[style.--graph-y.px]': 'view.viewport().y',
    '[style.--graph-scale]': 'view.viewport().scale',
    '(pointerdown)': 'grabGraph($event)',
    '(wheel)': 'wheel($event)',
    '(gesturestart)': 'startPinch($event)',
    '(gesturechange)': 'pinch($event)',
    '(pointermove)': 'move($event)',
    '(pointerup)': 'drop($event)',
    '(pointercancel)': 'cancel()',
    '(contextmenu)': 'openMenu($event)',
  },
})
export class WorkflowGraph {
  protected readonly store = inject(FactoryStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly menus = inject(FactoryMenus);
  /** Asks for the ways to add a project, which another feature knows. */
  readonly projectWanted = output<MouseEvent>();

  protected readonly stageWidth = STAGE_WIDTH;
  private drag: Drag | undefined;
  private pinchedScale = 1;
  protected readonly dragging = signal(false);
  /** Whether the last press moved something: the click that ends it chooses nothing. */
  private dragged = false;
  /** Where the stage being dragged is, before it is saved. */
  protected readonly movedStage = signal<{ id: string; position: Point } | undefined>(undefined);
  /** The task being dragged, under the pointer. */
  protected readonly carried = signal<{ entry: FactoryTask; position: Point } | undefined>(
    undefined,
  );

  protected readonly stages = computed(() => {
    const moved = this.movedStage();
    return (this.store.workflow()?.stages ?? []).map((stage) => {
      const tasks = this.store
        .inWorkflow()
        .filter((entry) => entry.stage.id === stage.id)
        // The wider marks first, for the rows to be full.
        .sort((one, other) => Number(!!other.tests) - Number(!!one.tests));
      const placed = moved?.id === stage.id ? { ...stage, ...moved.position } : stage;
      return { stage: placed, tasks, box: stageBox(placed, placesOf(tasks)) };
    });
  });
  private readonly boxes = computed(() => this.stages().map((entry) => entry.box));
  /** Where the input being dragged is, before it is saved. */
  private readonly movedInput = signal<Point | undefined>(undefined);
  protected readonly input = computed(() => {
    const workflow = this.store.workflow();
    const stages = this.stages().map((entry) => entry.stage);
    return workflow && { ...inputOf({ ...workflow, stages }), ...this.movedInput() };
  });
  private readonly everyBox = computed(() => {
    const input = this.input();
    return input ? [...this.boxes(), inputBox(input)] : this.boxes();
  });
  /** The input leads to the stage new tasks enter by. */
  protected readonly inputDrawing = computed(() => {
    const workflow = this.store.workflow();
    const toStageId = workflow && entryStage(workflow)?.id;
    const link = { fromStageId: INPUT_ID, toStageId: toStageId ?? '', condition: '' };
    return drawLinks([link], this.everyBox());
  });
  protected readonly view = new GraphView(this.everyBox, () => this.store.workflow()?.id);
  protected readonly drawing = computed(() =>
    drawLinks(this.store.workflow()?.links ?? [], this.boxes()),
  );
  /** The links to add a stage on: those of the stages, then that of the input, which is not one. */
  protected readonly insertions = computed(() => [
    ...this.drawing().curves.map((curve) => ({ ...curve, inserted: curve.link })),
    ...this.inputDrawing().curves.map((curve) => ({ ...curve, inserted: undefined })),
  ]);
  /** The stage that starts the link under the pointer, and the one that ends it. */
  protected readonly hoveredLink = signal('');
  /** The link being pulled out of a stage, up to the pointer. */
  private readonly pulling = signal<{ fromId: string; position: Point } | undefined>(undefined);
  protected readonly pulled = computed(() => {
    const pulling = this.pulling();
    const from = this.boxes().find((box) => box.id === pulling?.fromId);
    return pulling && from && { path: drawPulledLink(from, pulling.position) };
  });
  /** The stage a dropped task would go to, or a link would lead to. */
  protected readonly targetId = computed(() => {
    const pulling = this.pulling();
    const position = (this.carried() ?? pulling)?.position;
    const targetId = position && stageAt(this.boxes(), position);
    return targetId === pulling?.fromId ? undefined : targetId;
  });

  /** Opens the menu of what is under the pointer, rather than drag it: Control-click presses it too. */
  protected openMenu(event: MouseEvent, held: Held = {}): void {
    this.cancel();
    this.contextMenu.openAt(
      event,
      held.entry
        ? this.menus.forTask(held.entry)
        : held.stage
          ? this.menus.forStage(held.stage)
          : this.menus.forGraph(() => this.view.recenter()),
    );
  }

  protected keyOf(link: Link): string {
    return `${link.fromStageId} ${link.toStageId}`;
  }

  /** Opens the menu of a link, to give it a condition or remove it. */
  protected openLinkMenu(event: MouseEvent, link: Link): void {
    event.stopPropagation();
    this.contextMenu.openAt(event, this.menus.forLink(link));
  }

  protected grab(event: PointerEvent, held: Held): void {
    this.dragged = false;
    if (event.button === 0) {
      this.hold(event, held);
    }
  }

  /** Takes the graph by its background, or from anywhere with the middle button. */
  protected grabGraph(event: PointerEvent): void {
    const background = !(event.target as HTMLElement).closest(
      'button, app-workflow-stage, app-input-block',
    );
    if (event.button === MIDDLE_BUTTON || (event.button === 0 && background)) {
      this.hold(event, {});
    }
  }

  private hold(event: PointerEvent, held: Held): void {
    (event.target as HTMLElement).setPointerCapture?.(event.pointerId);
    this.drag = {
      ...held,
      pointerId: event.pointerId,
      start: { x: event.clientX, y: event.clientY },
      origin: this.view.viewport(),
      place: this.view.placeOf(event),
    };
  }

  protected move(event: PointerEvent): void {
    const drag = this.drag;
    if (!drag || event.pointerId !== drag.pointerId) {
      return;
    }
    const offset = { x: event.clientX - drag.start.x, y: event.clientY - drag.start.y };
    if (!this.dragged && Math.hypot(offset.x, offset.y) < DRAG_THRESHOLD) {
      return;
    }
    this.dragged = true;
    this.dragging.set(true);
    if (drag.stage) {
      this.view.hold();
      const { x, y } = this.view.placeOf(event);
      const position = movedBy(drag.stage, { x: x - drag.place.x, y: y - drag.place.y });
      this.movedStage.set({ id: drag.stage.id, position });
    } else if (drag.input) {
      this.view.hold();
      const { x, y } = this.view.placeOf(event);
      this.movedInput.set(movedBy(drag.input, { x: x - drag.place.x, y: y - drag.place.y }));
    } else if (drag.entry) {
      this.carried.set({ entry: drag.entry, position: this.view.placeOf(event) });
    } else if (drag.linkedFrom) {
      this.view.hold();
      this.pulling.set({ fromId: drag.linkedFrom.id, position: this.view.placeOf(event) });
    } else {
      this.view.place({ x: drag.origin.x + offset.x, y: drag.origin.y + offset.y });
    }
  }

  protected drop(event: PointerEvent): void {
    if (event.pointerId !== this.drag?.pointerId) {
      return;
    }
    // No click on a stage or a task follows a move of the graph.
    this.dragged &&= !!(this.drag.stage ?? this.drag.entry);
    const workflow = this.store.workflow();
    const moved = this.movedStage();
    const carried = this.carried();
    const pulling = this.pulling();
    const targetId = this.targetId();
    const input = this.movedInput();
    if (workflow && moved) {
      void this.store.moveStage(workflow, moved.id, moved.position);
    } else if (input) {
      this.changeInput(input);
    } else if (carried && targetId && targetId !== carried.entry.stage.id) {
      void this.store.moveTask(carried.entry, targetId);
    } else if (pulling && targetId) {
      void this.store.edit((edited) => withNewLink(edited, pulling.fromId, targetId));
    }
    this.cancel();
  }

  protected cancel(): void {
    this.drag = undefined;
    this.movedStage.set(undefined);
    this.movedInput.set(undefined);
    this.carried.set(undefined);
    this.pulling.set(undefined);
    this.dragging.set(false);
  }

  /** Moves the graph, or zooms with a modifier, as a pinch does on some systems. */
  protected wheel(event: WheelEvent): void {
    event.preventDefault();
    const { x, y, scale } = this.view.viewport();
    if (event.ctrlKey || event.metaKey) {
      const factor = Math.exp(-event.deltaY * WHEEL_SCALE_SPEED);
      this.view.scaleTo(scale * factor, this.view.pointOf(event));
    } else {
      this.view.place({ x: x - event.deltaX, y: y - event.deltaY });
    }
  }

  protected startPinch(event: Event): void {
    event.preventDefault();
    this.pinchedScale = this.view.viewport().scale;
  }

  protected pinch(event: Event): void {
    event.preventDefault();
    const pinch = event as PinchEvent;
    this.view.scaleTo(this.pinchedScale * pinch.scale, this.view.pointOf(pinch));
  }

  protected chooseStage(stage: Stage): void {
    if (!this.endedDrag()) {
      this.store.showStage(stage.id);
    }
  }

  protected chooseTask(entry: FactoryTask): void {
    if (!this.endedDrag()) {
      this.store.showTask(entry);
    }
  }

  /** Arranges the stages, each with the room of its tasks, and shows the whole graph. */
  protected arrange(): void {
    const heights = new Map(this.boxes().map((box) => [box.id, box.height]));
    void this.store.arrange((stage) => heights.get(stage.id) ?? STAGE_HEIGHT);
    this.view.recenter();
  }

  /** Adds a stage and shows the whole graph, with it. */
  protected addStage(): void {
    void this.store.addStage();
    this.view.recenter();
  }

  protected nudge(stage: Stage, step: Point): void {
    const workflow = this.store.workflow();
    if (workflow) {
      this.view.hold();
      void this.store.moveStage(workflow, stage.id, movedBy(stage, step));
    }
  }

  protected changeInput(changes: Partial<Input>): void {
    void this.store.edit((workflow) => withInput(workflow, changes));
  }

  protected nudgeInput(input: Input, step: Point): void {
    this.view.hold();
    this.changeInput(movedBy(input, step));
  }

  private endedDrag(): boolean {
    const dragged = this.dragged;
    this.dragged = false;
    return dragged;
  }
}

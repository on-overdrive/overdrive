// CodeMirror's merge view, loaded with the first review so the window opens faster.
import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands';
import {
  HighlightStyle,
  LanguageDescription,
  bracketMatching,
  indentOnInput,
  syntaxHighlighting,
} from '@codemirror/language';
import { languages } from '@codemirror/language-data';
import {
  MergeView,
  getChunks,
  getOriginalDoc,
  unifiedMergeView,
  updateOriginalDoc,
} from '@codemirror/merge';
import {
  highlightSelectionMatches,
  openSearchPanel,
  search,
  searchKeymap,
} from '@codemirror/search';
import {
  Annotation,
  ChangeSet,
  Compartment,
  EditorState,
  StateEffect,
  StateField,
  type Extension,
  type Range,
} from '@codemirror/state';
import {
  Decoration,
  EditorView,
  ViewPlugin,
  WidgetType,
  drawSelection,
  highlightActiveLine,
  keymap,
  lineNumbers,
  type DecorationSet,
} from '@codemirror/view';
import { tags } from '@lezer/highlight';
import { HIGHLIGHT_STYLE } from './code-editor-setup';
import type { LineAnnotation, ChosenLines, InlineSlot, ReviewSide } from './merge-editor';

/** Lines kept around a change when the unchanged ones fold away. */
const UNCHANGED_MARGIN = 4;
const UNCHANGED_MINIMUM_SIZE = 8;

/** Tags the full grammars emit beyond the ones the script editor colours. */
const REVIEW_HIGHLIGHT_STYLE = HighlightStyle.define([
  { tag: [tags.typeName, tags.className, tags.namespace], color: 'var(--color-warning)' },
  { tag: [tags.propertyName, tags.attributeName], color: 'var(--color-info)' },
  { tag: [tags.tagName, tags.meta], color: 'var(--color-accent)' },
  {
    tag: [tags.function(tags.propertyName), tags.definition(tags.variableName)],
    color: 'var(--color-text-strong)',
    fontWeight: '600',
  },
]);

const MERGE_THEME = EditorView.theme({
  '&': {
    backgroundColor: 'var(--color-field)',
    color: 'var(--color-text-strong)',
    fontSize: 'var(--text-sm)',
  },
  '&.cm-focused': { outline: 'none' },
  '.cm-scroller': { fontFamily: 'var(--font-mono)', lineHeight: '1.55' },
  '.cm-content': { caretColor: 'var(--color-accent)' },
  '.cm-cursor': { borderLeftColor: 'var(--color-accent)' },
  '.cm-gutters': {
    backgroundColor: 'var(--color-field)',
    color: 'var(--color-text-subtle)',
    border: 'none',
  },
  '.cm-lineNumbers .cm-gutterElement': { cursor: 'pointer', paddingLeft: 'var(--space-2)' },
  '.cm-lineNumbers .cm-gutterElement:hover': {
    backgroundColor: 'var(--color-accent-soft)',
    color: 'var(--color-accent-strong)',
  },
  '.cm-activeLine': { backgroundColor: 'var(--color-hover)' },
  '&.cm-focused .cm-selectionBackground, .cm-selectionBackground, ::selection': {
    backgroundColor: 'var(--color-selection)',
  },
  '.cm-selectionMatch': { backgroundColor: 'var(--color-accent-soft)' },
  '&.cm-merge-a .cm-changedLine, .cm-deletedChunk': {
    backgroundColor: 'var(--color-diff-deletion)',
  },
  '&.cm-merge-b .cm-changedLine': { backgroundColor: 'var(--color-diff-addition)' },
  '&.cm-merge-a .cm-changedText': {
    background: 'color-mix(in srgb, var(--color-diff-deletion-strong) 30%, transparent)',
  },
  '&.cm-merge-b .cm-changedText': {
    background: 'color-mix(in srgb, var(--color-diff-addition-strong) 30%, transparent)',
  },
  '&.cm-merge-a .cm-changedLineGutter': { background: 'var(--color-diff-deletion-strong)' },
  '&.cm-merge-b .cm-changedLineGutter': { background: 'var(--color-diff-addition-strong)' },
  '.cm-collapsedLines': {
    background: 'var(--color-diff-hunk)',
    color: 'var(--color-text-muted)',
    fontSize: 'var(--text-xs)',
  },
  /* As wide as the visible code, not the longest line, and held in view
     while the code scrolls sideways. */
  '.cm-inlineSlot': {
    position: 'sticky',
    left: 'var(--inline-slot-left, 0)',
    boxSizing: 'border-box',
    width: 'var(--inline-slot-width, 100%)',
  },
  '.cm-annotatedLine': {
    boxShadow: 'inset 3px 0 0 var(--color-accent)',
  },
  '.cm-annotation': {
    margin: '2px var(--space-3) 4px',
    padding: 'var(--space-1) var(--space-2)',
    borderLeft: '3px solid var(--color-accent)',
    borderRadius: 'var(--radius-sm)',
    background: 'var(--color-surface-raised)',
    color: 'var(--color-text)',
    fontFamily: 'var(--font-sans)',
    fontSize: 'var(--text-xs)',
    lineHeight: '1.45',
    whiteSpace: 'pre-wrap',
  },
  '.cm-annotation[data-tone="bug"]': { borderLeftColor: 'var(--color-danger)' },
  '.cm-annotation[data-tone="risk"]': { borderLeftColor: 'var(--color-warning)' },
  '.cm-annotation[data-tone="question"], .cm-annotation[data-tone="suggestion"]': {
    borderLeftColor: 'var(--color-info)',
  },
  '.cm-annotation-label': { marginRight: 'var(--space-1)', fontWeight: '600' },
  '.cm-panels': {
    backgroundColor: 'var(--color-surface-raised)',
    color: 'var(--color-text)',
    fontFamily: 'var(--font-sans)',
    fontSize: 'var(--text-xs)',
  },
  '.cm-panels-top': { borderBottom: '1px solid var(--color-border)' },
  '.cm-search': {
    display: 'flex',
    flexWrap: 'wrap',
    alignItems: 'center',
    gap: 'var(--space-2)',
    padding: 'var(--space-2) var(--space-3)',
  },
  '.cm-search br': { display: 'none' },
  '.cm-search label': { display: 'inline-flex', alignItems: 'center', gap: '4px' },
  '.cm-textfield': {
    margin: '0',
    padding: '3px var(--space-2)',
    border: '1px solid var(--color-border)',
    borderRadius: 'var(--radius-sm)',
    background: 'var(--color-field)',
    color: 'var(--color-text-strong)',
    font: 'inherit',
  },
  '.cm-textfield:focus': { outline: 'none', borderColor: 'var(--color-accent)' },
  '.cm-button': {
    margin: '0',
    padding: '3px var(--space-2)',
    border: '1px solid var(--color-border)',
    borderRadius: 'var(--radius-sm)',
    backgroundImage: 'none',
    backgroundColor: 'transparent',
    color: 'var(--color-text)',
    font: 'inherit',
    cursor: 'pointer',
  },
  '.cm-button:hover': { backgroundColor: 'var(--color-hover)' },
  '.cm-panel.cm-search [name=close]': {
    color: 'var(--color-text-muted)',
    fontSize: 'var(--text-md)',
    cursor: 'pointer',
  },
  '.cm-searchMatch': {
    backgroundColor: 'color-mix(in srgb, var(--color-warning) 30%, transparent)',
  },
  '.cm-searchMatch-selected': {
    backgroundColor: 'color-mix(in srgb, var(--color-warning) 60%, transparent)',
  },
});

/** The colours of the unified view, where one editor shows both versions. */
const UNIFIED_THEME = EditorView.theme({
  '.cm-changedLine': { backgroundColor: 'var(--color-diff-addition)' },
  '.cm-changedText': {
    background: 'color-mix(in srgb, var(--color-diff-addition-strong) 30%, transparent)',
  },
  '.cm-changedLineGutter': { background: 'var(--color-diff-addition-strong)' },
  '.cm-deletedLineGutter': { background: 'var(--color-diff-deletion-strong)' },
  '.cm-deletedChunk': { backgroundColor: 'var(--color-diff-deletion)' },
  '.cm-deletedChunk .cm-deletedText': {
    background: 'color-mix(in srgb, var(--color-diff-deletion-strong) 30%, transparent)',
  },
  '.cm-deletedChunk del': { textDecoration: 'none' },
});

/** Marks a text replaced from the disk, which is no edit of the user. */
const externalChange = Annotation.define<boolean>();

/** The comments and findings shown under their lines. */
const setAnnotations = StateEffect.define<LineAnnotation[]>();

class AnnotationWidget extends WidgetType {
  constructor(private readonly annotation: LineAnnotation) {
    super();
  }

  override eq(other: AnnotationWidget): boolean {
    return (
      other.annotation.label === this.annotation.label &&
      other.annotation.text === this.annotation.text &&
      other.annotation.tone === this.annotation.tone
    );
  }

  override toDOM(): HTMLElement {
    const element = document.createElement('div');
    element.className = 'cm-annotation';
    element.dataset['tone'] = this.annotation.tone;
    const label = document.createElement('span');
    label.className = 'cm-annotation-label';
    label.textContent = this.annotation.label;
    element.append(label, this.annotation.text);
    return element;
  }
}

/** The element the page shows under a line, or none. */
const setInlineSlot = StateEffect.define<InlineSlot | undefined>();

class InlineSlotWidget extends WidgetType {
  constructor(private readonly element: HTMLElement) {
    super();
  }

  override eq(other: InlineSlotWidget): boolean {
    return other.element === this.element;
  }

  override toDOM(): HTMLElement {
    const wrapper = document.createElement('div');
    wrapper.className = 'cm-inlineSlot';
    wrapper.append(this.element);
    return wrapper;
  }

  /** The element handles its own keys and clicks, not the editor. */
  override ignoreEvent(): boolean {
    return true;
  }
}

/** Measures the visible width of the code, beside the line numbers, for the slot. */
const inlineSlotGeometry = ViewPlugin.define((view) => {
  const measure = (): void =>
    view.requestMeasure({
      read: () => {
        const gutters = view.dom.querySelector<HTMLElement>('.cm-gutters')?.offsetWidth ?? 0;
        return { left: gutters, width: Math.max(0, view.scrollDOM.clientWidth - gutters) };
      },
      write: ({ left, width }) => {
        view.dom.style.setProperty('--inline-slot-left', `${left}px`);
        view.dom.style.setProperty('--inline-slot-width', `${width}px`);
      },
    });
  measure();
  return {
    update: (update) => {
      if (update.geometryChanged) {
        measure();
      }
    },
  };
});

const inlineSlotField = StateField.define<DecorationSet>({
  create: () => Decoration.none,
  update(decorations, transaction) {
    let updated = decorations.map(transaction.changes);
    for (const effect of transaction.effects) {
      if (effect.is(setInlineSlot)) {
        const slot = effect.value;
        const document = transaction.state.doc;
        updated = slot
          ? Decoration.set([
              Decoration.widget({
                widget: new InlineSlotWidget(slot.element),
                block: true,
                // After the notes of the line, as a reply comes after them.
                side: 2,
              }).range(document.line(Math.min(Math.max(slot.line, 1), document.lines)).to),
            ])
          : Decoration.none;
      }
    }
    return updated;
  },
  provide: (field) => EditorView.decorations.from(field),
});

const annotationField = StateField.define<DecorationSet>({
  create: () => Decoration.none,
  update(decorations, transaction) {
    let updated = decorations.map(transaction.changes);
    for (const effect of transaction.effects) {
      if (effect.is(setAnnotations)) {
        updated = buildAnnotations(transaction.state, effect.value);
      }
    }
    return updated;
  },
  provide: (field) => EditorView.decorations.from(field),
});

function buildAnnotations(state: EditorState, annotations: LineAnnotation[]): DecorationSet {
  const ranges: Range<Decoration>[] = [];
  for (const annotation of annotations) {
    const line = state.doc.line(Math.min(Math.max(annotation.line, 1), state.doc.lines));
    ranges.push(Decoration.line({ class: 'cm-annotatedLine' }).range(line.from));
    ranges.push(
      Decoration.widget({ widget: new AnnotationWidget(annotation), block: true, side: 1 }).range(
        line.to,
      ),
    );
  }
  return Decoration.set(ranges, true);
}

/** A merge view on screen, driven by the component. */
export interface MountedMergeEditor {
  /** Replaces the texts, keeping the scroll, when the file changed on disk. */
  setDocuments(base: string, current: string): void;
  setAnnotations(annotations: LineAnnotation[]): void;
  /** Shows an element under a line, or takes it away. */
  setInlineSlot(slot: InlineSlot | undefined): void;
  /** Opens the search of the worktree side. */
  openSearch(): void;
  reveal(side: ReviewSide, line: number): void;
  /** The selection of the worktree side, to keep when the editor is mounted again. */
  selection(): EditorSelectionRange;
  destroy(): void;
}

/** A selection by its anchor and its head, offsets in the worktree's text. */
export interface EditorSelectionRange {
  anchor: number;
  head: number;
}

export interface MergeEditorOptions {
  base: string;
  current: string;
  /** The path of the file, which picks its language. */
  path: string;
  changed: (current: string) => void;
  linesChosen: (lines: ChosenLines) => void;
  saveRequested: () => void;
  /** One column, the removed lines between the others, rather than side by side. */
  unified?: boolean;
  /** Where the cursor of the worktree side starts, as an editor mounted before left it. */
  selection?: EditorSelectionRange;
}

/** The starting selection, kept within the text. */
function startingSelection(options: MergeEditorOptions): EditorSelectionRange | undefined {
  const length = options.current.length;
  const selection = options.selection;
  return selection
    ? { anchor: Math.min(selection.anchor, length), head: Math.min(selection.head, length) }
    : undefined;
}

/** Brings a kept cursor into view, once the editor knows its lines. */
function showSelection(view: EditorView, options: MergeEditorOptions): void {
  if (options.selection && options.selection.head > 0) {
    view.dispatch({
      effects: EditorView.scrollIntoView(view.state.selection.main.head, { y: 'center' }),
    });
  }
}

/** What each editor of a review has, whichever version it shows. */
function sideExtensions(
  side: ReviewSide,
  options: MergeEditorOptions,
  languageCompartment: Compartment,
): Extension[] {
  return [
    lineNumbers({
      domEventHandlers: {
        mousedown: (view, block) => {
          options.linesChosen(chosenLines(view, side, view.state.doc.lineAt(block.from).number));
          return true;
        },
      },
    }),
    highlightActiveLine(),
    drawSelection(),
    bracketMatching(),
    highlightSelectionMatches(),
    syntaxHighlighting(HIGHLIGHT_STYLE),
    syntaxHighlighting(REVIEW_HIGHLIGHT_STYLE),
    search({ top: true }),
    languageCompartment.of([]),
    annotationField,
    inlineSlotField,
    inlineSlotGeometry,
    MERGE_THEME,
  ];
}

/** What the editor of the worktree adds: edits, saving, and telling of them. */
function currentExtensions(options: MergeEditorOptions): Extension[] {
  return [
    history(),
    indentOnInput(),
    keymap.of([
      {
        key: 'Mod-s',
        run: () => {
          options.saveRequested();
          return true;
        },
      },
      indentWithTab,
      ...defaultKeymap,
      ...historyKeymap,
      ...searchKeymap,
    ]),
    EditorView.contentAttributes.of({ 'aria-label': 'Current version' }),
    EditorView.updateListener.of((update) => {
      const fromUser = update.transactions.some(
        (transaction) => transaction.docChanged && !transaction.annotation(externalChange),
      );
      if (fromUser) {
        options.changed(update.state.doc.toString());
      }
    }),
  ];
}

function reveal(editor: EditorView, line: number): void {
  const target = editor.state.doc.line(Math.min(Math.max(line, 1), editor.state.doc.lines));
  editor.dispatch({
    selection: { anchor: target.from },
    effects: EditorView.scrollIntoView(target.from, { y: 'center' }),
  });
}

/** Mounts the review of a file side by side, or in one column when unified. */
export function mountMergeEditor(
  parent: HTMLElement,
  options: MergeEditorOptions,
): MountedMergeEditor {
  return options.unified ? mountUnified(parent, options) : mountSideBySide(parent, options);
}

function mountSideBySide(parent: HTMLElement, options: MergeEditorOptions): MountedMergeEditor {
  const languageCompartment = new Compartment();
  const view = new MergeView({
    parent,
    a: {
      doc: options.base,
      extensions: [
        ...sideExtensions('base', options, languageCompartment),
        EditorState.readOnly.of(true),
        keymap.of(searchKeymap),
        EditorView.contentAttributes.of({ 'aria-label': 'Base version' }),
      ],
    },
    b: {
      doc: options.current,
      selection: startingSelection(options),
      extensions: [
        ...sideExtensions('current', options, languageCompartment),
        ...currentExtensions(options),
      ],
    },
    revertControls: 'a-to-b',
    highlightChanges: true,
    gutter: true,
    collapseUnchanged: { margin: UNCHANGED_MARGIN, minSize: UNCHANGED_MINIMUM_SIZE },
  });
  showSelection(view.b, options);
  void loadLanguage(options.path).then((language) => {
    for (const editor of [view.a, view.b]) {
      editor.dispatch({ effects: languageCompartment.reconfigure(language) });
    }
  });
  return {
    setDocuments(base, current) {
      replaceDocument(view.a, base);
      replaceDocument(view.b, current);
    },
    setAnnotations(annotations) {
      view.a.dispatch({
        effects: setAnnotations.of(annotations.filter((annotation) => annotation.side === 'base')),
      });
      view.b.dispatch({
        effects: setAnnotations.of(
          annotations.filter((annotation) => annotation.side === 'current'),
        ),
      });
    },
    setInlineSlot(slot) {
      view.a.dispatch({ effects: setInlineSlot.of(slot?.side === 'base' ? slot : undefined) });
      view.b.dispatch({ effects: setInlineSlot.of(slot?.side === 'current' ? slot : undefined) });
      // Moved into the editor, the element lost the focus it asked for.
      slot?.element.querySelector<HTMLElement>('[autofocus]')?.focus();
    },
    reveal(side, line) {
      reveal(side === 'base' ? view.a : view.b, line);
    },
    openSearch() {
      openSearchPanel(view.b);
    },
    selection() {
      const { anchor, head } = view.b.state.selection.main;
      return { anchor, head };
    },
    destroy() {
      view.destroy();
    },
  };
}

/**
 * One editor holding the worktree, the removed lines of the base shown
 * between its own. Notes and lines of the base go to the line of the
 * worktree where the base's line stood.
 */
function mountUnified(parent: HTMLElement, options: MergeEditorOptions): MountedMergeEditor {
  const languageCompartment = new Compartment();
  const view = new EditorView({
    parent,
    doc: options.current,
    selection: startingSelection(options),
    extensions: [
      ...sideExtensions('current', options, languageCompartment),
      ...currentExtensions(options),
      unifiedMergeView({
        original: options.base,
        highlightChanges: true,
        gutter: true,
        mergeControls: false,
        collapseUnchanged: { margin: UNCHANGED_MARGIN, minSize: UNCHANGED_MINIMUM_SIZE },
      }),
      UNIFIED_THEME,
    ],
  });
  void loadLanguage(options.path).then((language) => {
    view.dispatch({ effects: languageCompartment.reconfigure(language) });
  });
  showSelection(view, options);
  const onCurrent = <T extends { side: ReviewSide; line: number }>(item: T): T =>
    item.side === 'base' ? { ...item, line: currentLineOfBase(view.state, item.line) } : item;
  return {
    setDocuments(base, current) {
      const original = getOriginalDoc(view.state);
      const next = base.replace(/\r\n?/g, '\n');
      if (original.toString() !== next) {
        const changes = ChangeSet.of(changeBetween(original.toString(), next), original.length);
        view.dispatch({
          effects: updateOriginalDoc.of({ doc: changes.apply(original), changes }),
        });
      }
      replaceDocument(view, current);
    },
    setAnnotations(annotations) {
      view.dispatch({ effects: setAnnotations.of(annotations.map(onCurrent)) });
    },
    setInlineSlot(slot) {
      view.dispatch({ effects: setInlineSlot.of(slot && onCurrent(slot)) });
      slot?.element.querySelector<HTMLElement>('[autofocus]')?.focus();
    },
    reveal(side, line) {
      reveal(view, side === 'base' ? currentLineOfBase(view.state, line) : line);
    },
    openSearch() {
      openSearchPanel(view);
    },
    selection() {
      const { anchor, head } = view.state.selection.main;
      return { anchor, head };
    },
    destroy() {
      view.destroy();
    },
  };
}

/** The line of the worktree where a line of the base stands, or stood. */
export function currentLineOfBase(state: EditorState, baseLine: number): number {
  const original = getOriginalDoc(state);
  const position = original.line(Math.min(Math.max(baseLine, 1), original.lines)).from;
  let mapped = position;
  for (const chunk of getChunks(state)?.chunks ?? []) {
    if (chunk.fromA > position) {
      break;
    }
    mapped = position < chunk.toA ? chunk.fromB : position - chunk.toA + chunk.toB;
  }
  return state.doc.lineAt(Math.min(mapped, state.doc.length)).number;
}

/** The clicked line, or the selected lines when the selection holds it. */
function chosenLines(view: EditorView, side: ReviewSide, clicked: number): ChosenLines {
  const selection = view.state.selection.main;
  const document = view.state.doc;
  let [start, end] = [clicked, clicked];
  if (!selection.empty) {
    const [first, last] = [
      document.lineAt(selection.from).number,
      document.lineAt(selection.to).number,
    ];
    if (clicked >= first && clicked <= last) {
      [start, end] = [first, last];
    }
  }
  return {
    side,
    start,
    end,
    text: document.sliceString(document.line(start).from, document.line(end).to),
  };
}

/** The smallest replacement turning one text into the other. */
export function changeBetween(
  previous: string,
  next: string,
): { from: number; to: number; insert: string } {
  const shortest = Math.min(previous.length, next.length);
  let start = 0;
  while (start < shortest && previous.charCodeAt(start) === next.charCodeAt(start)) {
    start++;
  }
  let end = 0;
  while (
    end < shortest - start &&
    previous.charCodeAt(previous.length - 1 - end) === next.charCodeAt(next.length - 1 - end)
  ) {
    end++;
  }
  return { from: start, to: previous.length - end, insert: next.slice(start, next.length - end) };
}

/**
 * Puts a text read from the disk in place, changing only what differs: the
 * merge view works its diff out from the changes, and replacing the whole
 * document would mark every line as changed. The editor keeps its lines with
 * \n, the disk may have \r\n.
 */
function replaceDocument(view: EditorView, text: string): void {
  const next = text.replace(/\r\n?/g, '\n');
  const previous = view.state.doc.toString();
  if (previous !== next) {
    view.dispatch({
      changes: changeBetween(previous, next),
      annotations: externalChange.of(true),
    });
  }
}

async function loadLanguage(path: string): Promise<Extension> {
  const description = LanguageDescription.matchFilename(languages, path.split('/').pop() ?? path);
  if (!description) {
    return [];
  }
  try {
    return await description.load();
  } catch {
    return [];
  }
}

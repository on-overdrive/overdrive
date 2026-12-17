// CodeMirror, loaded with the first editor so the window opens faster.
import { defaultKeymap, history, historyKeymap, indentWithTab } from '@codemirror/commands';
import {
  HighlightStyle,
  StreamLanguage,
  bracketMatching,
  indentOnInput,
  syntaxHighlighting,
  type StreamParser,
} from '@codemirror/language';
import { javascript } from '@codemirror/legacy-modes/mode/javascript';
import { powerShell } from '@codemirror/legacy-modes/mode/powershell';
import { python } from '@codemirror/legacy-modes/mode/python';
import { shell } from '@codemirror/legacy-modes/mode/shell';
import { highlightSelectionMatches, searchKeymap } from '@codemirror/search';
import { Compartment, EditorState, type Extension } from '@codemirror/state';
import {
  EditorView,
  drawSelection,
  highlightActiveLine,
  highlightActiveLineGutter,
  keymap,
  lineNumbers,
} from '@codemirror/view';
import { tags } from '@lezer/highlight';

/** Syntaxes the editor colours; others show as plain text. */
const PARSERS: Record<string, StreamParser<unknown>> = {
  shell: shell as StreamParser<unknown>,
  powershell: powerShell as StreamParser<unknown>,
  python: python as StreamParser<unknown>,
  javascript: javascript as StreamParser<unknown>,
};

/** Colours from the theme of the application, so the editor follows it. */
export const HIGHLIGHT_STYLE = HighlightStyle.define([
  { tag: [tags.keyword, tags.controlKeyword, tags.operatorKeyword], color: 'var(--color-accent)' },
  { tag: [tags.string, tags.special(tags.string)], color: 'var(--color-diff-addition-strong)' },
  {
    tag: [tags.comment, tags.lineComment, tags.blockComment],
    color: 'var(--color-text-subtle)',
    fontStyle: 'italic',
  },
  { tag: [tags.number, tags.bool, tags.atom], color: 'var(--color-warning)' },
  { tag: [tags.variableName, tags.special(tags.variableName)], color: 'var(--color-info)' },
  {
    tag: [tags.function(tags.variableName), tags.standard(tags.variableName)],
    color: 'var(--color-text-strong)',
    fontWeight: '600',
  },
]);

/** Tags the full grammars emit beyond the ones the script editor colours. */
export const REVIEW_HIGHLIGHT_STYLE = HighlightStyle.define([
  { tag: [tags.typeName, tags.className, tags.namespace], color: 'var(--color-warning)' },
  { tag: [tags.propertyName, tags.attributeName], color: 'var(--color-info)' },
  { tag: [tags.tagName, tags.meta], color: 'var(--color-accent)' },
  {
    tag: [tags.function(tags.propertyName), tags.definition(tags.variableName)],
    color: 'var(--color-text-strong)',
    fontWeight: '600',
  },
]);

const EDITOR_THEME = EditorView.theme({
  '&': {
    height: '100%',
    backgroundColor: 'var(--color-field)',
    color: 'var(--color-text-strong)',
    fontSize: 'var(--text-sm)',
  },
  '&.cm-focused': { outline: 'none' },
  '.cm-scroller': { fontFamily: 'var(--font-mono)', lineHeight: '1.55' },
  '.cm-content': { caretColor: 'var(--color-accent)', padding: 'var(--space-3) 0' },
  '.cm-cursor': { borderLeftColor: 'var(--color-accent)' },
  '.cm-gutters': {
    backgroundColor: 'var(--color-field)',
    color: 'var(--color-text-subtle)',
    border: 'none',
  },
  '.cm-activeLine, .cm-activeLineGutter': { backgroundColor: 'var(--color-hover)' },
  '&.cm-focused .cm-selectionBackground, .cm-selectionBackground, ::selection': {
    backgroundColor: 'var(--color-selection)',
  },
  '.cm-selectionMatch': { backgroundColor: 'var(--color-accent-soft)' },
  '.cm-matchingBracket': { outline: '1px solid var(--color-border-strong)' },
});

/** An editor on screen, driven by the component. */
export interface MountedEditor {
  setValue(value: string): void;
  setLanguage(language: string): void;
  setLanguageExtension(extension: Extension): void;
  /** Scrolls the line to the middle and selects it, so the match shows. */
  scrollToLine(line: number): void;
  destroy(): void;
}

export interface EditorOptions {
  value: string;
  language: string;
  label: string;
  changed: (value: string) => void;
}

export function mountEditor(parent: HTMLElement, options: EditorOptions): MountedEditor {
  const languageCompartment = new Compartment();
  const view = new EditorView({
    parent,
    state: EditorState.create({
      doc: options.value,
      extensions: [
        lineNumbers(),
        highlightActiveLineGutter(),
        highlightActiveLine(),
        drawSelection(),
        history(),
        indentOnInput(),
        bracketMatching(),
        highlightSelectionMatches(),
        syntaxHighlighting(HIGHLIGHT_STYLE),
        keymap.of([indentWithTab, ...defaultKeymap, ...historyKeymap, ...searchKeymap]),
        languageCompartment.of(languageExtension(options.language)),
        EDITOR_THEME,
        EditorView.contentAttributes.of({ 'aria-label': options.label }),
        EditorView.updateListener.of((update) => {
          if (update.docChanged) {
            options.changed(update.state.doc.toString());
          }
        }),
      ],
    }),
  });
  return {
    setValue(value) {
      if (view.state.doc.toString() !== value) {
        const head = Math.min(view.state.selection.main.head, value.length);
        view.dispatch({
          changes: { from: 0, to: view.state.doc.length, insert: value },
          selection: { anchor: head },
        });
      }
    },
    setLanguage(language) {
      view.dispatch({ effects: languageCompartment.reconfigure(languageExtension(language)) });
    },
    setLanguageExtension(extension) {
      view.dispatch({ effects: languageCompartment.reconfigure(extension) });
    },
    scrollToLine(line) {
      const target = view.state.doc.line(Math.min(Math.max(line, 1), view.state.doc.lines));
      view.dispatch({
        selection: { anchor: target.from, head: target.to },
        effects: EditorView.scrollIntoView(target.from, { y: 'center' }),
      });
    },
    destroy() {
      view.destroy();
    },
  };
}

function languageExtension(language: string) {
  const parser = PARSERS[language];
  return parser ? StreamLanguage.define(parser) : [];
}

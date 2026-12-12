// The sterile editor: an explicit extension list (docs/hld.md §3.7). Nothing
// here may complete, close or suggest code.
import { defaultKeymap, history, historyKeymap, indentWithTab } from "@codemirror/commands";
import { go } from "@codemirror/lang-go";
import { bracketMatching, defaultHighlightStyle, indentOnInput, indentUnit, syntaxHighlighting } from "@codemirror/language";
import { lintGutter, setDiagnostics, type Diagnostic } from "@codemirror/lint";
import { MergeView } from "@codemirror/merge";
import { Compartment, EditorState, type Extension } from "@codemirror/state";
import { drawSelection, EditorView, keymap, lineNumbers } from "@codemirror/view";
import type { CheckDiagnostic } from "./api.ts";
import { diagnosticOffset } from "./logic.ts";

const quiet = EditorView.contentAttributes.of({
  spellcheck: "false",
  autocorrect: "off",
  autocapitalize: "off",
  autocomplete: "off",
});

const reading: Extension = [
  lineNumbers(),
  syntaxHighlighting(defaultHighlightStyle),
  go(),
  EditorState.tabSize.of(4),
  quiet,
];

export class Editor {
  private readonly view: EditorView;
  private readonly locked = new Compartment();

  constructor(parent: HTMLElement) {
    this.view = new EditorView({ parent });
    this.load("", false);
  }

  // load replaces the document and its undo history.
  load(code: string, readOnly: boolean): void {
    this.view.setState(
      EditorState.create({
        doc: code,
        extensions: [
          reading,
          history(),
          drawSelection(),
          indentOnInput(),
          indentUnit.of("\t"),
          bracketMatching(),
          lintGutter(),
          this.locked.of(EditorState.readOnly.of(readOnly)),
          keymap.of([...defaultKeymap, ...historyKeymap, indentWithTab]),
        ],
      }),
    );
  }

  lock(): void {
    this.view.dispatch({ effects: this.locked.reconfigure(EditorState.readOnly.of(true)) });
  }

  code(): string {
    return this.view.state.doc.toString();
  }

  focus(): void {
    this.view.focus();
  }

  // mark underlines the diagnostics of the exercise file; test files are not shown.
  mark(diagnostics: CheckDiagnostic[]): void {
    const doc = this.view.state.doc;
    const marks: Diagnostic[] = diagnostics
      .filter((d) => !d.file.endsWith("_test.go") && d.line >= 1 && d.line <= doc.lines)
      .map((d) => {
        const line = doc.line(d.line);
        const from = line.from + diagnosticOffset(line.text, d.col);
        return { from, to: line.to, severity: d.severity, message: d.message };
      })
      .sort((a, b) => a.from - b.from);
    this.view.dispatch(setDiagnostics(this.view.state, marks));
  }
}

// review shows the user's code next to the solution, both read-only.
export function review(parent: HTMLElement, user: string, solution: string): MergeView {
  const side = (doc: string) => ({ doc, extensions: [reading, EditorState.readOnly.of(true)] });
  return new MergeView({ parent, a: side(user), b: side(solution) });
}

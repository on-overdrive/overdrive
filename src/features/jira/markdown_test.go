package jira

import (
	"encoding/json"
	"testing"
)

func TestWikiMarkupBecomesMarkdown(t *testing.T) {
	cases := []struct{ name, source, want string }{
		{"heading", "h2. Context\r\nSafari loops.", "## Context\n\nSafari loops."},
		{"bold side by side", "*one* *two* and 2 * 3 * 4", "**one** **two** and 2 * 3 * 4"},
		{"bold and italic", "*_both_* and _italic_, +under+", "**_both_** and _italic_, under"},
		{"marks touching a word", "pre{*}fix{*} and {_}it{_}s", "pre**fix** and *it*s"},
		{"monospace", `run {{npm_run\_all}} now`, "run `npm_run_all` now"},
		{"color", "{color:#ff0000}*Urgent*{color}", "**Urgent**"},
		{"nested lists", "Steps:\n# Open\n## Sign in\n## Leave\n# Close\n* Other", "Steps:\n\n1. Open\n   1. Sign in\n   2. Leave\n2. Close\n- Other"},
		{"bullets under a number", "# Open\n#* the menu\n# Close", "1. Open\n   - the menu\n2. Close"},
		{"code between items", "# Run\n{code:bash}\nmake\n{code}\n# Read", "1. Run\n\n```bash\nmake\n```\n\n2. Read"},
		{"continued item", "* first\nstill first\n\nafter", "- first\n   still first\n\nafter"},
		{"code is left alone", "{code:title=A.java|language=java}\n*a* = [b|c];\n\n\n\nh1. no\n{code}", "```java\n*a* = [b|c];\n\n\n\nh1. no\n```"},
		{"noformat", "{noformat}a_b *c*{noformat}", "```\na_b *c*\n```"},
		{"code inside a line", "call {code}a*b*c{code} first", "call `a*b*c` first"},
		{"links", "[the docs|https://example.test/a_b_(c)] or [https://example.test/x_y_z]", "[the docs](https://example.test/a_b_%28c%29) or https://example.test/x_y_z"},
		{"smart link", "[https://example.test/1|https://example.test/1|smart-link]", "https://example.test/1"},
		{"mail", "[ada@example.test|mailto:ada@example.test]", "ada@example.test"},
		{"brackets", "[WIP] array[0]", "[WIP] array[0]"},
		{"mentions", "[~ada] and [~accountid:5b10:ac]", "@ada and @user"},
		{"image", "!shot 1.png|width=300! Done! Really!", "`shot 1.png` Done! Really!"},
		{"escapes", `snake\_case \[x\] \{y\} 1 \- 2`, "snake_case [x] {y} 1 - 2"},
		{"line break", `one\\ two`, "one\ntwo"},
		{"quotes", "bq. short\n{quote}\nlong\n* item\n{quote}\nafter", "> short\n\n> long\n> \n> - item\n\nafter"},
		{"panel", "{panel:title=Note|bgColor=#fff}\nRead me\n{panel}", "**Note**\n\nRead me"},
		{"rule", "a\n----\nb", "a\n\n---\n\nb"},
		{"table", "||Name||Link||\n|a|[x|https://e.test]|\n|b\nc|{{d|e}}|", "| Name | Link |\n| --- | --- |\n| a | [x](https://e.test) |\n| b c | `d\\|e` |"},
		{"table without a header", "||Key|value|\n||Other||", "|  |  |\n| --- | --- |\n| **Key** | value |\n| **Other** |  |"},
		{"already Markdown", "## Title\n\n- **bold** and `code`\n# x", "## Title\n\n- **bold** and `code`\n# x"},
		{"Markdown typed in the editor", `\*\*bold\*\* in \#1`, "**bold** in #1"},
		{"unfinished markup", "{code}\nopen *a and [b| c", "{code}\nopen *a and [b| c"},
		{"empty", "", ""},
	}
	for _, each := range cases {
		t.Run(each.name, func(t *testing.T) {
			if got := wikiToMarkdown(each.source); got != each.want {
				t.Fatalf("got\n%q\nwant\n%q", got, each.want)
			}
		})
	}
}

func TestDocumentsBecomeMarkdown(t *testing.T) {
	source := `{"type":"doc","content":[
		{"type":"heading","attrs":{"level":2},"content":[{"type":"text","text":"Context"}]},
		{"type":"paragraph","content":[{"type":"text","text":"See "},{"type":"text","text":"the docs ","marks":[{"type":"link","attrs":{"href":"https://e.test"}},{"type":"strong"}]},{"type":"mention","attrs":{"text":"@Ada"}},{"type":"hardBreak"},{"type":"text","text":"x_y","marks":[{"type":"code"}]}]},
		{"type":"orderedList","attrs":{"order":2},"content":[
			{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"Open"}]},{"type":"bulletList","content":[{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"menu"}]}]}]}]},
			{"type":"listItem","content":[{"type":"paragraph","content":[{"type":"text","text":"Close"}]}]}]},
		{"type":"taskList","content":[{"type":"taskItem","attrs":{"state":"DONE"},"content":[{"type":"text","text":"Ship"}]}]},
		{"type":"codeBlock","attrs":{"language":"go"},"content":[{"type":"text","text":"a := 1"}]},
		{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableHeader","content":[{"type":"paragraph","content":[{"type":"text","text":"A|B"}]}]}]},{"type":"tableRow","content":[{"type":"tableCell","content":[{"type":"paragraph","content":[{"type":"text","text":"1"}]}]}]}]}]}`
	want := "## Context\n\nSee **[the docs](https://e.test)** @Ada\n`x_y`\n\n2. Open\n   - menu\n3. Close\n\n- ☑ Ship\n\n```go\na := 1\n```\n\n| A\\|B |\n| --- |\n| 1 |"
	if got := markdownOf(json.RawMessage(source)); got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
	if got := markdownOf(json.RawMessage(`null`)); got != "" {
		t.Fatalf("no description reads %q", got)
	}
}

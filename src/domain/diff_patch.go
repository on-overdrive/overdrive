package domain

import (
	"fmt"
	"strings"
)

// NoNewlineMarker is the line git writes after a line missing its final
// newline.
const NoNewlineMarker = `\ No newline at end of file`

// Patch writes a patch holding one hunk of a file, which
// `git apply` accepts to stage, unstage or discard that hunk alone.
func (hunk Hunk) Patch(path string) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "diff --git a/%s b/%s\n--- a/%s\n+++ b/%s\n", path, path, path, path)
	fmt.Fprintf(&builder, "@@ -%d,%d +%d,%d @@\n", hunk.OldStart, hunk.OldLines, hunk.NewStart, hunk.NewLines)
	for _, line := range hunk.Lines {
		switch line.Kind {
		case DiffLineKindAddition:
			builder.WriteString("+" + line.Content + "\n")
		case DiffLineKindDeletion:
			builder.WriteString("-" + line.Content + "\n")
		default:
			builder.WriteString(" " + line.Content + "\n")
		}
		if line.NoNewlineAtEndOld && line.Kind != DiffLineKindAddition || line.NoNewlineAtEndNew && line.Kind == DiffLineKindAddition {
			builder.WriteString(NoNewlineMarker + "\n")
		}
	}
	return builder.String()
}

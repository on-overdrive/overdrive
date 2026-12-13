package conversations

import (
	"regexp"
	"strings"
)

// maximumReportLength bounds the report of a subagent sent to the interface:
// longer than the output of other tools, since it is there to be read.
const maximumReportLength = 20000

// Notices of the messages an agent gets from others.
const (
	SubagentReportNotice = "A subagent sent its report"
	AgentMessageNotice   = "Another agent sent a message"
)

// claudeAgentMessageTag opens a message Claude Code gives the agent from
// another one, recorded like a message of the user.
const claudeAgentMessageTag = "<agent-message"

// claudeAgentMessageIntroduction comes before the tag when the message starts
// a turn.
const claudeAgentMessageIntroduction = "Another Claude session sent a message:"

// subagentReportMark opens the final report of a subagent, among the messages
// of other agents.
const subagentReportMark = "[Subagent hand-back]"

// subagentReportStart ends what Claude Code tells the agent about a report.
const subagentReportStart = "The report follows:\n"

var claudeAgentMessage = regexp.MustCompile(`(?s)<agent-message from="([^"]*)"[^>]*>\n?(.*?)\s*</agent-message>`)

// isAgentMessage tells whether a text recorded as the user's comes from
// another agent.
func isAgentMessage(text string) bool {
	return strings.HasPrefix(text, claudeAgentMessageTag) || strings.HasPrefix(text, claudeAgentMessageIntroduction)
}

// readAgentMessage shows a message of another agent: the report of a subagent
// becomes the output of the call that started it, the others a notice.
func readAgentMessage(builder *builder, line claudeLine, text string) {
	notice := AgentMessageNotice
	if match := claudeAgentMessage.FindStringSubmatch(text); match != nil && strings.HasPrefix(match[2], subagentReportMark) {
		if builder.report(match[1], subagentReport(match[2])) {
			return
		}
		notice = SubagentReportNotice
	}
	builder.add(RoleNotice, line.UUID, line.Timestamp, Part{Kind: PartText, Text: notice})
}

// subagentReport is the report alone, without its introduction nor the
// indentation Claude Code adds to each of its lines.
func subagentReport(body string) string {
	if _, report, found := strings.Cut(body, subagentReportStart); found {
		body = report
	}
	lines := strings.Split(body, "\n")
	for index, line := range lines {
		lines[index] = strings.TrimPrefix(line, "  ")
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// report records the report of a subagent on the call that started it, whose
// result names the subagent. It returns false when no call does.
func (builder *builder) report(agentID string, report string) bool {
	if agentID == "" {
		return false
	}
	for toolID, tool := range builder.tools {
		if tool.Subagent != nil && strings.Contains(tool.Output, agentID) {
			tool.Output = clipTo(report, maximumReportLength)
			builder.reported[toolID] = true
			return true
		}
	}
	return false
}

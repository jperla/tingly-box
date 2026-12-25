package claude

import (
	"strings"

	"github.com/tingly-dev/tingly-box/agentboot"
)

// EnvEnableToolSearch, "false", makes Claude Code offer MCP tools with the
// first model request instead of behind its ToolSearch tool.
const EnvEnableToolSearch = "ENABLE_TOOL_SEARCH"

// EnvTerminalMCPTools lists MCP tools (mcp__server__tool, comma-separated)
// whose successful result ends the turn: Claude Code then accepts an empty
// answer after the call instead of sending "[Your previous response had no
// visible output. Please continue …]" and asking the model again. A failed
// call of such a tool does not count. Verified against CLI 2.1.337; older
// CLIs ignore it.
const EnvTerminalMCPTools = "CLAUDE_CODE_TERMINAL_MCP_TOOLS"

// toolGroups are Claude Code's own tools in each neutral group.
var toolGroups = map[agentboot.ToolGroup][]string{
	agentboot.ToolShell:        {"Bash"},
	agentboot.ToolFiles:        {"Write", "Edit"},
	agentboot.ToolSearch:       {"Glob", "Grep"},
	agentboot.ToolSubagents:    {"Agent", "Task"},
	agentboot.ToolWeb:          {"WebFetch", "WebSearch"},
	agentboot.ToolNotebook:     {"NotebookEdit"},
	agentboot.ToolAskUser:      {"AskUserQuestion"},
	agentboot.ToolCrossSession: {toolSendMessage, toolListAgents},
	agentboot.ToolScheduling:   {"CronCreate", "CronDelete", "CronList", "ScheduleWakeup", "RemoteTrigger"},
}

// disallowedTools is --disallowedTools: the caller's own names, then the
// tools of each group turned off, in order.
func disallowedTools(opts agentboot.ExecutionOptions) []string {
	out := append([]string(nil), opts.DisallowedTools...)
	for _, g := range opts.ToolsOff {
		out = append(out, toolGroups[g]...)
	}
	return out
}

// allowedTools is --allowedTools: the caller's own names, then every tool of
// each host tool server that needs no approval.
func allowedTools(opts agentboot.ExecutionOptions) []string {
	out := append([]string(nil), opts.AllowedTools...)
	for _, server := range opts.HostToolsAllowed {
		out = append(out, "mcp__"+server)
	}
	return out
}

// terminalTools is the value of EnvTerminalMCPTools for the launch's end-turn
// tools, empty when there are none.
func terminalTools(opts agentboot.ExecutionOptions) string {
	names := make([]string, 0, len(opts.EndTurnTools))
	for _, t := range opts.EndTurnTools {
		names = append(names, "mcp__"+t.Server+"__"+t.Name)
	}
	return strings.Join(names, ",")
}

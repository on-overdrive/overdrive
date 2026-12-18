package app

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Registering the events lets the binding generator emit their TypeScript
// types and lets Wails check the payload of every emitted event.
func init() {
	application.RegisterEvent[domain.TerminalOutputEvent](domain.EventTerminalOutput)
	application.RegisterEvent[domain.TerminalExitedEvent](domain.EventTerminalExited)
	application.RegisterEvent[domain.TerminalProgramChangedEvent](domain.EventTerminalProgramChanged)
	application.RegisterEvent[domain.Task](domain.EventTaskChanged)
	application.RegisterEvent[domain.TaskStatusChangedEvent](domain.EventTaskStatusChanged)
	application.RegisterEvent[domain.AgentStatusChangedEvent](domain.EventAgentStatusChanged)
	application.RegisterEvent[domain.TaskRemovedEvent](domain.EventTaskRemoved)
	application.RegisterEvent[domain.WorktreeCreationProgressEvent](domain.EventWorktreeCreationProgress)
	application.RegisterEvent[domain.DiffChangedEvent](domain.EventDiffChanged)
	application.RegisterEvent[domain.AgentSessionChangedEvent](domain.EventAgentSessionChanged)
	application.RegisterEvent[domain.NotificationOpenedEvent](domain.EventNotificationOpened)
	application.RegisterEvent[domain.ThemesChangedEvent](domain.EventThemesChanged)
	application.RegisterEvent[domain.PluginsChangedEvent](domain.EventPluginsChanged)
	application.RegisterEvent[domain.PluginSettingsChangedEvent](domain.EventPluginSettingsChanged)
	application.RegisterEvent[domain.PluginPermissionRequestedEvent](domain.EventPluginPermissionRequested)
	application.RegisterEvent[domain.PluginPermissionDecidedEvent](domain.EventPluginPermissionDecided)
	application.RegisterEvent[domain.AgentUsage](domain.EventUsageChanged)
	application.RegisterEvent[domain.UsageAlertEvent](domain.EventUsageAlert)
	application.RegisterEvent[domain.BudgetReachedEvent](domain.EventBudgetReached)
	application.RegisterEvent[domain.NotificationSoundEvent](domain.EventNotificationSound)
	application.RegisterEvent[domain.TerminalFilesDroppedEvent](domain.EventTerminalFilesDropped)
	application.RegisterEvent[domain.TerminalFilesDroppedEvent](domain.EventChatFilesDropped)
	application.RegisterEvent[domain.ProjectEvent](domain.EventProjectAdded)
	application.RegisterEvent[domain.ProjectEvent](domain.EventProjectRemoving)
	application.RegisterEvent[domain.ScriptFailedEvent](domain.EventScriptFailed)
	application.RegisterEvent[domain.PullRequestBoardReadEvent](domain.EventPullRequestBoardRead)
	application.RegisterEvent[domain.PullRequestChangedEvent](domain.EventPullRequestChanged)
	application.RegisterEvent[domain.SchedulesChangedEvent](domain.EventSchedulesChanged)
	application.RegisterEvent[domain.SSHAccessRequestedEvent](domain.EventSSHAccessRequested)
	application.RegisterEvent[domain.SSHAccessDecidedEvent](domain.EventSSHAccessDecided)
	application.RegisterEvent[domain.SSHTunnelsChangedEvent](domain.EventSSHTunnelsChanged)
	application.RegisterEvent[domain.BabysitterChangedEvent](domain.EventBabysitterChanged)
	application.RegisterEvent[domain.StayAwakeChangedEvent](domain.EventStayAwakeChanged)
	application.RegisterEvent[domain.BuildFinishedEvent](domain.EventBuildFinished)
	application.RegisterEvent[domain.SubagentsChangedEvent](domain.EventSubagentsChanged)
	application.RegisterEvent[domain.BackgroundShellsChangedEvent](domain.EventBackgroundShellsChanged)
	application.RegisterEvent[domain.ProjectRunChangedEvent](domain.EventProjectRunChanged)
	application.RegisterEvent[domain.ProjectRunAddressesEvent](domain.EventProjectRunAddresses)
	application.RegisterEvent[domain.RemoteControlChangedEvent](domain.EventRemoteControlChanged)
	application.RegisterEvent[domain.BotActivityEvent](domain.EventBotActivity)
	application.RegisterEvent[domain.BotMessageEvent](domain.EventBotMessage)
	application.RegisterEvent[domain.NotificationsChangedEvent](domain.EventNotificationsChanged)
	application.RegisterEvent[domain.AutomergeChangedEvent](domain.EventAutomergeChanged)
}

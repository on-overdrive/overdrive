// Package app owns the application lifecycle: it creates the Wails
// application, wires the feature services and opens the main window. It holds
// no business logic.
package app

import (
	"embed"
	"net/http"
	"runtime"

	"github.com/overdrive-app/overdrive/src/features/plugins"
	"github.com/overdrive-app/overdrive/src/features/windowchrome"
	"github.com/overdrive-app/overdrive/src/shared/runtimeguard"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	applicationName        = "overdrive"
	applicationDescription = "Local-first cockpit for coding agents"

	mainWindowTitle     = "overdrive"
	mainWindowWidth     = 1440
	mainWindowHeight    = 900
	mainWindowMinWidth  = 960
	mainWindowMinHeight = 600
)

// Run creates the Wails application and blocks until the last window is
// closed.
func Run(frontendAssets embed.FS) error {
	forgetCallingAgent()
	featureServices, err := newServices()
	if err != nil {
		return err
	}
	defer featureServices.shutdown()

	instance := application.New(application.Options{
		Name:        applicationName,
		Description: applicationDescription,
		// Checked before the services start: a second instance quits here.
		SingleInstance: singleInstance(featureServices),
		Services: []application.Service{
			application.NewService(&lifecycle{services: featureServices}),
			application.NewService(featureServices.Terminals),
			application.NewService(featureServices.Projects),
			application.NewService(featureServices.Worktrees),
			application.NewService(featureServices.Agents),
			application.NewService(featureServices.ClaudeAccounts),
			application.NewService(featureServices.Tasks),
			application.NewService(featureServices.Sessions),
			application.NewService(featureServices.Conversations),
			application.NewService(featureServices.Dictation),
			application.NewService(featureServices.Contexts),
			application.NewService(featureServices.Layouts),
			application.NewService(featureServices.Notifications),
			application.NewService(featureServices.Diffs),
			application.NewService(featureServices.SourceControl),
			application.NewService(featureServices.Themes),
			application.NewService(featureServices.Plugins),
			application.NewService(featureServices.WindowChrome),
			application.NewService(featureServices.ApplicationMenu),
			application.NewService(featureServices.Usage),
			application.NewService(featureServices.Activity),
			application.NewService(featureServices.Jira),
			application.NewService(featureServices.Linear),
			application.NewService(featureServices.Scripts),
			application.NewService(featureServices.ProjectRuns),
			application.NewService(featureServices.Checks),
			application.NewService(featureServices.Reviews),
			application.NewService(featureServices.Editors),
			application.NewService(featureServices.Files),
			application.NewService(featureServices.Ports),
			application.NewService(featureServices.Updates),
			application.NewService(featureServices.Schedules),
			application.NewService(featureServices.Workflows),
			application.NewService(featureServices.Blueprints),
			application.NewService(featureServices.WorkflowHelp),
			application.NewService(featureServices.WorkflowTests),
			application.NewService(featureServices.ProjectChoice),
			application.NewService(featureServices.Babysitter),
			application.NewService(featureServices.Automerge),
			application.NewService(featureServices.Assistant),
			application.NewService(featureServices.CodeReview),
			application.NewService(featureServices.SSH),
			application.NewService(featureServices.SandboxExits),
			application.NewService(featureServices.StayAwake),
			application.NewService(featureServices.Onboarding),
			application.NewService(featureServices.Bots),
			application.NewService(featureServices.MCPServers),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(frontendAssets),
			// The guard comes first, so that no plugin frame reaches the
			// runtime; the plugins serve their files to their frames.
			Middleware: func(next http.Handler) http.Handler {
				return runtimeguard.Middleware(plugins.Middleware(featureServices.Plugins, next))
			},
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		// Notification sounds play without a click in the page.
		Windows: application.WindowsOptions{
			AdditionalBrowserArgs: []string{"--autoplay-policy=no-user-gesture-required"},
		},
	})

	windowOptions := application.WebviewWindowOptions{
		Title:            mainWindowTitle,
		Width:            mainWindowWidth,
		Height:           mainWindowHeight,
		MinWidth:         mainWindowMinWidth,
		MinHeight:        mainWindowMinHeight,
		BackgroundColour: application.NewRGB(24, 24, 27),
		// On Windows the web title bar draws the minimise, maximise and
		// close buttons in place of the white system title bar.
		Frameless: runtime.GOOS == "windows",
		Mac: application.MacWindow{
			// The web title bar declares its own drag region through the
			// --wails-draggable CSS property, so its buttons stay clickable.
			Backdrop:           application.MacBackdropTranslucent,
			WebviewPreferences: soundPreferences(),
			TitleBar:           application.MacTitleBarHiddenInsetUnified,
		},
		URL: "/",
		// Dictation records the microphone. Left to WebKit, every page load
		// asks again, and a request it refuses or never shows stays refused
		// until the application restarts. macOS still asks the user once.
		// Plugin frames are sandboxed without allow="microphone", so this
		// does not reach them.
		Permissions: map[application.PermissionType]application.Permission{
			application.PermissionMicrophone: application.PermissionAllow,
		},
		// Files dropped on a terminal are typed there as paths.
		EnableFileDrop: true,
	}

	if err := configureUpdates(instance, featureServices.Updates); err != nil {
		return err
	}
	forwardEventsToFrontend(featureServices.bus, instance)
	window := instance.Window.NewWithOptions(windowOptions)
	featureServices.mainWindow = window
	window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		// A page that loads again has not closed the chats it showed.
		featureServices.Conversations.Requests().DetachAll()
		windowchrome.LockToolbar(window.NativeWindow())
		windowchrome.LetMouseThroughFileDrop()
	})
	showWindowWhenNotificationOpens(featureServices.bus, window)
	forwardDroppedFiles(featureServices.bus, window)

	return instance.Run()
}

// soundPreferences lets the web view play the notification sounds without a
// click in the page.
func soundPreferences() application.MacWebviewPreferences {
	preferences := application.MacWebviewPreferences{}
	preferences.EnableAutoplayWithoutUserAction.Set(true)
	return preferences
}

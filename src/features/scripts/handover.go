package scripts

// RunningScript is a script left running while the application restarts.
type RunningScript struct {
	ScriptID string `json:"scriptId"`
	Name     string `json:"name"`
	TaskID   string `json:"taskId"`
}

// HandOver returns the running scripts by terminal. It is a package function
// so it does not cross the Wails bridge.
func HandOver(service *Service) map[string]RunningScript {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	running := map[string]RunningScript{}
	for terminalID, script := range service.running {
		running[terminalID] = RunningScript{ScriptID: script.scriptID, Name: script.name, TaskID: script.taskID}
	}
	return running
}

// TakeOver follows the scripts of the terminals found again, so their failure
// is still reported.
func TakeOver(service *Service, running map[string]RunningScript, terminals map[string]bool) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	for terminalID, script := range running {
		if terminals[terminalID] {
			service.running[terminalID] = runningScript{scriptID: script.ScriptID, name: script.Name, taskID: script.TaskID}
		}
	}
}

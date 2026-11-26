package app

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/gouvern-ai/gouvern-ai/src/features/terminals"
	"github.com/gouvern-ai/gouvern-ai/src/shared/applicationpaths"
	"github.com/gouvern-ai/gouvern-ai/src/shared/database"
	"github.com/gouvern-ai/gouvern-ai/src/shared/eventbus"
	"github.com/gouvern-ai/gouvern-ai/src/shared/executablelookup"
)

// services holds the feature services exposed to the frontend and the
// internal components they share. Dependencies are wired here so features
// never construct each other.
type services struct {
	paths    applicationpaths.Paths
	database *sql.DB
	bus      *eventbus.Bus

	terminalManager *terminals.Manager
	Terminals       *terminals.Service
}

func newServices() (*services, error) {
	paths, err := applicationpaths.Resolve()
	if err != nil {
		return nil, err
	}
	connection, err := database.Open(paths.DatabaseFile())
	if err != nil {
		return nil, fmt.Errorf("opening the database: %w", err)
	}

	// Agents installed through version managers are only on the PATH of the
	// user's login shell.
	executablelookup.LoadLoginShellPath(context.Background())

	bus := eventbus.New()
	terminalManager := terminals.NewManager(bus)

	return &services{
		paths:           paths,
		database:        connection,
		bus:             bus,
		terminalManager: terminalManager,
		Terminals:       terminals.NewService(terminalManager),
	}, nil
}

// shutdown stops the running processes and closes the database.
func (featureServices *services) shutdown() {
	featureServices.terminalManager.Shutdown()
	_ = featureServices.database.Close()
}

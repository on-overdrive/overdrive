package sessions

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// SetProof keeps what recognises the token of the agent a session starts, in
// place of the one of its previous start. The token itself is not stored: an
// agent may read the database.
func (repository *Repository) SetProof(sessionID string, proof string) error {
	_, err := repository.database.Exec(`INSERT INTO agent_proofs (session_id, digest) VALUES (?, ?)
		ON CONFLICT (session_id) DO UPDATE SET digest = excluded.digest`, sessionID, proofDigest(proof))
	if err != nil {
		return fmt.Errorf("recording what proves the agent: %w", err)
	}
	return nil
}

// ProvenBy returns the session of the running agent a token belongs to.
func (repository *Repository) ProvenBy(proof string) (domain.AgentSession, error) {
	return repository.running(`id = (SELECT session_id FROM agent_proofs WHERE digest = ?)`, proofDigest(proof))
}

// WithoutProof returns the running session an agent says it is, when a version
// of Overdrive that gave no token started it. An empty terminal is any one.
func (repository *Repository) WithoutProof(taskID string, terminalID string) (domain.AgentSession, error) {
	return repository.running(`task_id = ? AND (? = '' OR terminal_id = ?) AND id NOT IN (SELECT session_id FROM agent_proofs)`,
		taskID, terminalID, terminalID)
}

func (repository *Repository) running(condition string, arguments ...any) (domain.AgentSession, error) {
	session, err := scanSession(repository.database.QueryRow(`SELECT `+sessionColumns+` FROM agent_sessions
		WHERE ended_at = '' AND `+condition+` ORDER BY started_at DESC LIMIT 1`, arguments...))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.AgentSession{}, failures.New(failures.KindNotFound, "no such agent runs")
	}
	return session, err
}

func proofDigest(proof string) string {
	digest := sha256.Sum256([]byte(proof))
	return hex.EncodeToString(digest[:])
}

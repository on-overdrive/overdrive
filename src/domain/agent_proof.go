package domain

import (
	"crypto/rand"
	"encoding/hex"
)

// AgentProofVariable holds the token that proves which agent runs a command of
// Overdrive. Only the environment of the agent holds it: it is never printed,
// written to a file or put on a command line, which other programs can read.
// Some agents hide the variables named as a token or a secret from their
// commands, so its name has neither.
const AgentProofVariable = "OVERDRIVE_AGENT_PROOF"

const agentProofByteCount = 32

// NewAgentProof returns a token nobody can guess.
func NewAgentProof() string {
	proof := make([]byte, agentProofByteCount)
	// It never fails: without randomness the program stops.
	_, _ = rand.Read(proof)
	return hex.EncodeToString(proof)
}

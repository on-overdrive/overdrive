-- What proves which agent runs a command of Overdrive: the digest of a token
-- only the process of the agent holds, replaced each time it starts.
CREATE TABLE agent_proofs (
    session_id TEXT PRIMARY KEY REFERENCES agent_sessions (id) ON DELETE CASCADE,
    digest TEXT NOT NULL UNIQUE
);

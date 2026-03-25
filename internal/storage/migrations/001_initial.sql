-- Initial schema for incident triage assistant
-- SQLite version

-- Incidents table
CREATE TABLE IF NOT EXISTS incidents (
    id TEXT PRIMARY KEY,
    alert_id TEXT NOT NULL,
    fingerprint TEXT UNIQUE NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    severity TEXT NOT NULL,
    status TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    resolved_at TIMESTAMP,
    alert_data TEXT,  -- JSON serialized alert data
    log_summary TEXT,
    metric_snapshot TEXT,  -- JSON serialized metrics
    root_cause_hypothesis TEXT,
    confidence REAL,
    tags TEXT,  -- JSON array
    assigned_to TEXT,
    runbook_url TEXT,
    resolution TEXT,
    postmortem_url TEXT
);

-- Indexes for incidents table
CREATE INDEX IF NOT EXISTS idx_incidents_fingerprint ON incidents(fingerprint);
CREATE INDEX IF NOT EXISTS idx_incidents_status ON incidents(status);
CREATE INDEX IF NOT EXISTS idx_incidents_severity ON incidents(severity);
CREATE INDEX IF NOT EXISTS idx_incidents_created_at ON incidents(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_incidents_updated_at ON incidents(updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_incidents_alert_id ON incidents(alert_id);

-- Incident embeddings table
CREATE TABLE IF NOT EXISTS incident_embeddings (
    incident_id TEXT PRIMARY KEY,
    embedding BLOB NOT NULL,
    embedding_model TEXT NOT NULL,
    embedding_dim INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL,
    FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE CASCADE
);

-- Similar incidents table (stores similarity relationships)
CREATE TABLE IF NOT EXISTS similar_incidents (
    incident_id TEXT NOT NULL,
    similar_incident_id TEXT NOT NULL,
    similarity_score REAL NOT NULL,
    created_at TIMESTAMP NOT NULL,
    PRIMARY KEY (incident_id, similar_incident_id),
    FOREIGN KEY (incident_id) REFERENCES incidents(id) ON DELETE CASCADE,
    FOREIGN KEY (similar_incident_id) REFERENCES incidents(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_similar_incidents_score ON similar_incidents(incident_id, similarity_score DESC);
CREATE INDEX IF NOT EXISTS idx_similar_incidents_reverse ON similar_incidents(similar_incident_id);

-- Schema version tracking
CREATE TABLE IF NOT EXISTS schema_migrations (
    version INTEGER PRIMARY KEY,
    applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    description TEXT
);

-- Insert initial migration record
INSERT OR IGNORE INTO schema_migrations (version, description)
VALUES (1, 'Initial schema with incidents, embeddings, and similarity tables');

package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/dmankovsky/incident-triage-assistant/internal/alert"
	pkgerrors "github.com/dmankovsky/incident-triage-assistant/pkg/errors"
)

// SQLiteStorage implements Storage interface using SQLite
type SQLiteStorage struct {
	db *sql.DB
}

// NewSQLiteStorage creates a new SQLite storage
func NewSQLiteStorage(dbPath string) (*SQLiteStorage, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, pkgerrors.NewStorageError("open", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	// Enable WAL mode for better concurrency
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		return nil, pkgerrors.NewStorageError("configure", err)
	}

	// Enable foreign keys
	if _, err := db.Exec("PRAGMA foreign_keys=ON"); err != nil {
		return nil, pkgerrors.NewStorageError("configure", err)
	}

	return &SQLiteStorage{db: db}, nil
}

// SaveIncident saves an incident to the database
func (s *SQLiteStorage) SaveIncident(ctx context.Context, incident *Incident) error {
	// Serialize JSON fields
	alertData, err := json.Marshal(incident.AlertData)
	if err != nil {
		return pkgerrors.NewStorageError("marshal_alert_data", err)
	}

	metricSnapshot, err := json.Marshal(incident.MetricSnapshot)
	if err != nil {
		return pkgerrors.NewStorageError("marshal_metrics", err)
	}

	tags, err := json.Marshal(incident.Tags)
	if err != nil {
		return pkgerrors.NewStorageError("marshal_tags", err)
	}

	query := `
		INSERT INTO incidents (
			id, alert_id, fingerprint, title, description, severity, status,
			created_at, updated_at, resolved_at, alert_data, log_summary,
			metric_snapshot, root_cause_hypothesis, confidence, tags,
			assigned_to, runbook_url, resolution, postmortem_url
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err = s.db.ExecContext(ctx, query,
		incident.ID,
		incident.AlertID,
		incident.Fingerprint,
		incident.Title,
		incident.Description,
		incident.Severity,
		incident.Status,
		incident.CreatedAt,
		incident.UpdatedAt,
		incident.ResolvedAt,
		string(alertData),
		incident.LogSummary,
		string(metricSnapshot),
		incident.RootCauseHypothesis,
		incident.Confidence,
		string(tags),
		incident.AssignedTo,
		incident.RunbookURL,
		incident.Resolution,
		incident.PostmortemURL,
	)

	if err != nil {
		return pkgerrors.NewStorageError("insert_incident", err)
	}

	return nil
}

// GetIncident retrieves an incident by ID
func (s *SQLiteStorage) GetIncident(ctx context.Context, id string) (*Incident, error) {
	query := `
		SELECT id, alert_id, fingerprint, title, description, severity, status,
			created_at, updated_at, resolved_at, alert_data, log_summary,
			metric_snapshot, root_cause_hypothesis, confidence, tags,
			assigned_to, runbook_url, resolution, postmortem_url
		FROM incidents
		WHERE id = ?
	`

	incident := &Incident{}
	var alertDataJSON, metricSnapshotJSON, tagsJSON string
	var resolvedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&incident.ID,
		&incident.AlertID,
		&incident.Fingerprint,
		&incident.Title,
		&incident.Description,
		&incident.Severity,
		&incident.Status,
		&incident.CreatedAt,
		&incident.UpdatedAt,
		&resolvedAt,
		&alertDataJSON,
		&incident.LogSummary,
		&metricSnapshotJSON,
		&incident.RootCauseHypothesis,
		&incident.Confidence,
		&tagsJSON,
		&incident.AssignedTo,
		&incident.RunbookURL,
		&incident.Resolution,
		&incident.PostmortemURL,
	)

	if err == sql.ErrNoRows {
		return nil, pkgerrors.ErrNotFound
	}
	if err != nil {
		return nil, pkgerrors.NewStorageError("query_incident", err)
	}

	// Deserialize JSON fields
	if alertDataJSON != "" {
		var alertData alert.Alert
		if err := json.Unmarshal([]byte(alertDataJSON), &alertData); err != nil {
			return nil, pkgerrors.NewStorageError("unmarshal_alert_data", err)
		}
		incident.AlertData = &alertData
	}

	if metricSnapshotJSON != "" {
		if err := json.Unmarshal([]byte(metricSnapshotJSON), &incident.MetricSnapshot); err != nil {
			return nil, pkgerrors.NewStorageError("unmarshal_metrics", err)
		}
	}

	if tagsJSON != "" {
		if err := json.Unmarshal([]byte(tagsJSON), &incident.Tags); err != nil {
			return nil, pkgerrors.NewStorageError("unmarshal_tags", err)
		}
	}

	if resolvedAt.Valid {
		incident.ResolvedAt = &resolvedAt.Time
	}

	return incident, nil
}

// GetIncidentByFingerprint retrieves an incident by fingerprint
func (s *SQLiteStorage) GetIncidentByFingerprint(ctx context.Context, fingerprint string) (*Incident, error) {
	query := `
		SELECT id, alert_id, fingerprint, title, description, severity, status,
			created_at, updated_at, resolved_at, alert_data, log_summary,
			metric_snapshot, root_cause_hypothesis, confidence, tags,
			assigned_to, runbook_url, resolution, postmortem_url
		FROM incidents
		WHERE fingerprint = ?
		ORDER BY created_at DESC
		LIMIT 1
	`

	incident := &Incident{}
	var alertDataJSON, metricSnapshotJSON, tagsJSON string
	var resolvedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, query, fingerprint).Scan(
		&incident.ID,
		&incident.AlertID,
		&incident.Fingerprint,
		&incident.Title,
		&incident.Description,
		&incident.Severity,
		&incident.Status,
		&incident.CreatedAt,
		&incident.UpdatedAt,
		&resolvedAt,
		&alertDataJSON,
		&incident.LogSummary,
		&metricSnapshotJSON,
		&incident.RootCauseHypothesis,
		&incident.Confidence,
		&tagsJSON,
		&incident.AssignedTo,
		&incident.RunbookURL,
		&incident.Resolution,
		&incident.PostmortemURL,
	)

	if err == sql.ErrNoRows {
		return nil, pkgerrors.ErrNotFound
	}
	if err != nil {
		return nil, pkgerrors.NewStorageError("query_incident", err)
	}

	// Deserialize JSON fields
	if alertDataJSON != "" {
		var alertData alert.Alert
		if err := json.Unmarshal([]byte(alertDataJSON), &alertData); err != nil {
			return nil, pkgerrors.NewStorageError("unmarshal_alert_data", err)
		}
		incident.AlertData = &alertData
	}

	if metricSnapshotJSON != "" {
		if err := json.Unmarshal([]byte(metricSnapshotJSON), &incident.MetricSnapshot); err != nil {
			return nil, pkgerrors.NewStorageError("unmarshal_metrics", err)
		}
	}

	if tagsJSON != "" {
		if err := json.Unmarshal([]byte(tagsJSON), &incident.Tags); err != nil {
			return nil, pkgerrors.NewStorageError("unmarshal_tags", err)
		}
	}

	if resolvedAt.Valid {
		incident.ResolvedAt = &resolvedAt.Time
	}

	return incident, nil
}

// UpdateIncident updates an existing incident
func (s *SQLiteStorage) UpdateIncident(ctx context.Context, incident *Incident) error {
	// Serialize JSON fields
	alertData, err := json.Marshal(incident.AlertData)
	if err != nil {
		return pkgerrors.NewStorageError("marshal_alert_data", err)
	}

	metricSnapshot, err := json.Marshal(incident.MetricSnapshot)
	if err != nil {
		return pkgerrors.NewStorageError("marshal_metrics", err)
	}

	tags, err := json.Marshal(incident.Tags)
	if err != nil {
		return pkgerrors.NewStorageError("marshal_tags", err)
	}

	incident.UpdatedAt = time.Now()

	query := `
		UPDATE incidents SET
			alert_id = ?, fingerprint = ?, title = ?, description = ?,
			severity = ?, status = ?, updated_at = ?, resolved_at = ?,
			alert_data = ?, log_summary = ?, metric_snapshot = ?,
			root_cause_hypothesis = ?, confidence = ?, tags = ?,
			assigned_to = ?, runbook_url = ?, resolution = ?, postmortem_url = ?
		WHERE id = ?
	`

	result, err := s.db.ExecContext(ctx, query,
		incident.AlertID,
		incident.Fingerprint,
		incident.Title,
		incident.Description,
		incident.Severity,
		incident.Status,
		incident.UpdatedAt,
		incident.ResolvedAt,
		string(alertData),
		incident.LogSummary,
		string(metricSnapshot),
		incident.RootCauseHypothesis,
		incident.Confidence,
		string(tags),
		incident.AssignedTo,
		incident.RunbookURL,
		incident.Resolution,
		incident.PostmortemURL,
		incident.ID,
	)

	if err != nil {
		return pkgerrors.NewStorageError("update_incident", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return pkgerrors.NewStorageError("check_update", err)
	}

	if rows == 0 {
		return pkgerrors.ErrNotFound
	}

	return nil
}

// ListIncidents lists incidents with filtering
func (s *SQLiteStorage) ListIncidents(ctx context.Context, opts ListOptions) ([]*Incident, error) {
	query := `SELECT id, alert_id, fingerprint, title, description, severity, status,
		created_at, updated_at, resolved_at, alert_data, log_summary,
		metric_snapshot, root_cause_hypothesis, confidence, tags,
		assigned_to, runbook_url, resolution, postmortem_url
		FROM incidents WHERE 1=1`

	args := []interface{}{}

	// Apply filters
	if opts.Status != "" {
		query += " AND status = ?"
		args = append(args, opts.Status)
	}

	if opts.Severity != "" {
		query += " AND severity = ?"
		args = append(args, opts.Severity)
	}

	if !opts.Since.IsZero() {
		query += " AND created_at >= ?"
		args = append(args, opts.Since)
	}

	if !opts.Until.IsZero() {
		query += " AND created_at <= ?"
		args = append(args, opts.Until)
	}

	// Sorting
	sortBy := "created_at"
	if opts.SortBy != "" {
		sortBy = opts.SortBy
	}

	sortOrder := "DESC"
	if opts.SortOrder != "" {
		sortOrder = opts.SortOrder
	}

	query += fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)

	// Pagination
	if opts.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, opts.Limit)
	}

	if opts.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, opts.Offset)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, pkgerrors.NewStorageError("list_incidents", err)
	}
	defer rows.Close()

	var incidents []*Incident
	for rows.Next() {
		incident := &Incident{}
		var alertDataJSON, metricSnapshotJSON, tagsJSON string
		var resolvedAt sql.NullTime

		err := rows.Scan(
			&incident.ID,
			&incident.AlertID,
			&incident.Fingerprint,
			&incident.Title,
			&incident.Description,
			&incident.Severity,
			&incident.Status,
			&incident.CreatedAt,
			&incident.UpdatedAt,
			&resolvedAt,
			&alertDataJSON,
			&incident.LogSummary,
			&metricSnapshotJSON,
			&incident.RootCauseHypothesis,
			&incident.Confidence,
			&tagsJSON,
			&incident.AssignedTo,
			&incident.RunbookURL,
			&incident.Resolution,
			&incident.PostmortemURL,
		)

		if err != nil {
			return nil, pkgerrors.NewStorageError("scan_incident", err)
		}

		// Deserialize JSON fields
		if alertDataJSON != "" {
			var alertData alert.Alert
			if err := json.Unmarshal([]byte(alertDataJSON), &alertData); err == nil {
				incident.AlertData = &alertData
			}
		}

		if metricSnapshotJSON != "" {
			json.Unmarshal([]byte(metricSnapshotJSON), &incident.MetricSnapshot)
		}

		if tagsJSON != "" {
			json.Unmarshal([]byte(tagsJSON), &incident.Tags)
		}

		if resolvedAt.Valid {
			incident.ResolvedAt = &resolvedAt.Time
		}

		incidents = append(incidents, incident)
	}

	return incidents, rows.Err()
}

// DeleteIncident deletes an incident
func (s *SQLiteStorage) DeleteIncident(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM incidents WHERE id = ?", id)
	if err != nil {
		return pkgerrors.NewStorageError("delete_incident", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return pkgerrors.NewStorageError("check_delete", err)
	}

	if rows == 0 {
		return pkgerrors.ErrNotFound
	}

	return nil
}

// SaveEmbedding saves an embedding vector for an incident
func (s *SQLiteStorage) SaveEmbedding(ctx context.Context, incidentID string, embedding []float32, model string) error {
	// Serialize embedding to bytes
	embeddingBytes, err := serializeEmbedding(embedding)
	if err != nil {
		return pkgerrors.NewStorageError("serialize_embedding", err)
	}

	query := `
		INSERT OR REPLACE INTO incident_embeddings (incident_id, embedding, embedding_model, embedding_dim, created_at)
		VALUES (?, ?, ?, ?, ?)
	`

	_, err = s.db.ExecContext(ctx, query, incidentID, embeddingBytes, model, len(embedding), time.Now())
	if err != nil {
		return pkgerrors.NewStorageError("save_embedding", err)
	}

	return nil
}

// GetEmbedding retrieves an embedding for an incident
func (s *SQLiteStorage) GetEmbedding(ctx context.Context, incidentID string) ([]float32, error) {
	var embeddingBytes []byte

	err := s.db.QueryRowContext(ctx, "SELECT embedding FROM incident_embeddings WHERE incident_id = ?", incidentID).
		Scan(&embeddingBytes)

	if err == sql.ErrNoRows {
		return nil, pkgerrors.ErrNotFound
	}
	if err != nil {
		return nil, pkgerrors.NewStorageError("get_embedding", err)
	}

	embedding, err := deserializeEmbedding(embeddingBytes)
	if err != nil {
		return nil, pkgerrors.NewStorageError("deserialize_embedding", err)
	}

	return embedding, nil
}

// DeleteEmbedding deletes an embedding
func (s *SQLiteStorage) DeleteEmbedding(ctx context.Context, incidentID string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM incident_embeddings WHERE incident_id = ?", incidentID)
	if err != nil {
		return pkgerrors.NewStorageError("delete_embedding", err)
	}
	return nil
}

// SaveSimilarIncidents saves similarity relationships
func (s *SQLiteStorage) SaveSimilarIncidents(ctx context.Context, incidentID string, similar []SimilarIncident) error {
	// Delete existing relationships
	_, err := s.db.ExecContext(ctx, "DELETE FROM similar_incidents WHERE incident_id = ?", incidentID)
	if err != nil {
		return pkgerrors.NewStorageError("delete_similar", err)
	}

	// Insert new relationships
	if len(similar) == 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return pkgerrors.NewStorageError("begin_transaction", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, "INSERT INTO similar_incidents (incident_id, similar_incident_id, similarity_score, created_at) VALUES (?, ?, ?, ?)")
	if err != nil {
		return pkgerrors.NewStorageError("prepare_insert", err)
	}
	defer stmt.Close()

	for _, sim := range similar {
		_, err := stmt.ExecContext(ctx, incidentID, sim.IncidentID, sim.Similarity, time.Now())
		if err != nil {
			return pkgerrors.NewStorageError("insert_similar", err)
		}
	}

	return tx.Commit()
}

// GetSimilarIncidents retrieves similar incidents
func (s *SQLiteStorage) GetSimilarIncidents(ctx context.Context, incidentID string) ([]SimilarIncident, error) {
	query := `
		SELECT s.similar_incident_id, s.similarity_score, i.title, i.description, i.root_cause_hypothesis, i.resolution, i.created_at
		FROM similar_incidents s
		JOIN incidents i ON s.similar_incident_id = i.id
		WHERE s.incident_id = ?
		ORDER BY s.similarity_score DESC
	`

	rows, err := s.db.QueryContext(ctx, query, incidentID)
	if err != nil {
		return nil, pkgerrors.NewStorageError("query_similar", err)
	}
	defer rows.Close()

	var results []SimilarIncident
	for rows.Next() {
		var sim SimilarIncident
		var occurredAt time.Time

		err := rows.Scan(&sim.IncidentID, &sim.Similarity, &sim.Title, &sim.Description, &sim.RootCause, &sim.Resolution, &occurredAt)
		if err != nil {
			return nil, pkgerrors.NewStorageError("scan_similar", err)
		}

		sim.OccurredAt = occurredAt
		results = append(results, sim)
	}

	return results, rows.Err()
}

// SearchSimilar performs similarity search (brute-force cosine similarity)
func (s *SQLiteStorage) SearchSimilar(ctx context.Context, embedding []float32, limit int, threshold float64) ([]SimilarityResult, error) {
	// Fetch all embeddings
	query := "SELECT incident_id, embedding FROM incident_embeddings"

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, pkgerrors.NewStorageError("query_embeddings", err)
	}
	defer rows.Close()

	var results []SimilarityResult

	for rows.Next() {
		var incidentID string
		var embeddingBytes []byte

		if err := rows.Scan(&incidentID, &embeddingBytes); err != nil {
			continue
		}

		storedEmbedding, err := deserializeEmbedding(embeddingBytes)
		if err != nil {
			continue
		}

		// Calculate cosine similarity
		similarity := cosineSimilarity(embedding, storedEmbedding)

		if similarity >= threshold {
			results = append(results, SimilarityResult{
				IncidentID: incidentID,
				Similarity: similarity,
			})
		}
	}

	// Sort by similarity (descending)
	sortSimilarityResults(results)

	// Limit results
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	// Fetch full incident data for top results
	for i := range results {
		incident, err := s.GetIncident(ctx, results[i].IncidentID)
		if err == nil {
			results[i].Incident = incident
		}
	}

	return results, nil
}

// GetStats retrieves storage statistics
func (s *SQLiteStorage) GetStats(ctx context.Context) (*Stats, error) {
	stats := &Stats{
		IncidentsBySeverity: make(map[string]int),
	}

	// Total incidents
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM incidents").Scan(&stats.TotalIncidents)
	if err != nil {
		return nil, pkgerrors.NewStorageError("count_incidents", err)
	}

	// Active incidents
	err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM incidents WHERE status = 'active'").Scan(&stats.ActiveIncidents)
	if err != nil {
		return nil, pkgerrors.NewStorageError("count_active", err)
	}

	// Resolved incidents
	err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM incidents WHERE status = 'resolved'").Scan(&stats.ResolvedIncidents)
	if err != nil {
		return nil, pkgerrors.NewStorageError("count_resolved", err)
	}

	// Total embeddings
	err = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM incident_embeddings").Scan(&stats.TotalEmbeddings)
	if err != nil {
		return nil, pkgerrors.NewStorageError("count_embeddings", err)
	}

	// Oldest and newest
	err = s.db.QueryRowContext(ctx, "SELECT MIN(created_at), MAX(created_at) FROM incidents").
		Scan(&stats.OldestIncident, &stats.NewestIncident)
	if err != nil && err != sql.ErrNoRows {
		return nil, pkgerrors.NewStorageError("query_dates", err)
	}

	// By severity
	rows, err := s.db.QueryContext(ctx, "SELECT severity, COUNT(*) FROM incidents GROUP BY severity")
	if err != nil {
		return nil, pkgerrors.NewStorageError("query_severity", err)
	}
	defer rows.Close()

	for rows.Next() {
		var severity string
		var count int
		if err := rows.Scan(&severity, &count); err == nil {
			stats.IncidentsBySeverity[severity] = count
		}
	}

	return stats, nil
}

// HealthCheck checks database connectivity
func (s *SQLiteStorage) HealthCheck(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// Close closes the database connection
func (s *SQLiteStorage) Close() error {
	return s.db.Close()
}

// Helper functions

// serializeEmbedding converts float32 slice to bytes
func serializeEmbedding(embedding []float32) ([]byte, error) {
	bytes := make([]byte, len(embedding)*4)
	for i, v := range embedding {
		bits := math.Float32bits(v)
		bytes[i*4] = byte(bits)
		bytes[i*4+1] = byte(bits >> 8)
		bytes[i*4+2] = byte(bits >> 16)
		bytes[i*4+3] = byte(bits >> 24)
	}
	return bytes, nil
}

// deserializeEmbedding converts bytes to float32 slice
func deserializeEmbedding(data []byte) ([]float32, error) {
	if len(data)%4 != 0 {
		return nil, fmt.Errorf("invalid embedding data length")
	}

	embedding := make([]float32, len(data)/4)
	for i := range embedding {
		bits := uint32(data[i*4]) |
			uint32(data[i*4+1])<<8 |
			uint32(data[i*4+2])<<16 |
			uint32(data[i*4+3])<<24
		embedding[i] = math.Float32frombits(bits)
	}
	return embedding, nil
}

// cosineSimilarity calculates cosine similarity between two vectors
func cosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

// sortSimilarityResults sorts results by similarity score (descending)
func sortSimilarityResults(results []SimilarityResult) {
	for i := 0; i < len(results)-1; i++ {
		for j := i + 1; j < len(results); j++ {
			if results[i].Similarity < results[j].Similarity {
				results[i], results[j] = results[j], results[i]
			}
		}
	}
}

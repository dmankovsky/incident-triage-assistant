# CLI Package

Command-line interface for the Incident Triage Assistant.

## Overview

The CLI provides a user-friendly command-line interface for analyzing alerts, querying past incidents, and managing the triage system. It wraps the core triage engine with convenient commands and output formatting.

## Commands

### `analyze` - Analyze Alerts

Perform complete triage analysis on an alert and generate a comprehensive report.

**Usage**:
```bash
# Analyze from file
incident-triage analyze --file alert.json

# Analyze from stdin
cat alert.json | incident-triage analyze --stdin

# Different output formats
incident-triage analyze --file alert.json --output json
incident-triage analyze --file alert.json --output markdown
incident-triage analyze --file alert.json --output slack

# Skip saving to database
incident-triage analyze --file alert.json --no-save

# Faster analysis (skip enrichment)
incident-triage analyze --file alert.json --no-enrich

# Verbose mode
incident-triage analyze --file alert.json --verbose
```

**Flags**:
- `--file, -f` - Alert file (JSON format)
- `--stdin` - Read alert from stdin
- `--output, -o` - Output format (text, json, markdown, slack)
- `--timeout` - Analysis timeout (default: 60s)
- `--no-save` - Don't save incident to database
- `--no-enrich` - Skip metric and log enrichment
- `--verbose, -v` - Verbose output

**Example Alert JSON**:
```json
{
  "status": "firing",
  "labels": {
    "alertname": "HighAPIErrorRate",
    "severity": "critical",
    "service": "api"
  },
  "annotations": {
    "summary": "API Error Rate Above Threshold",
    "description": "API experiencing 5% error rate"
  },
  "startsAt": "2024-01-15T10:00:00Z"
}
```

### `query` - Query Incidents

Search and retrieve past incidents from the database.

**Usage**:
```bash
# Get incident by ID
incident-triage query --id inc-123

# Find by fingerprint
incident-triage query --fingerprint abc123

# Text-based similarity search
incident-triage query --search "database timeout"

# List recent incidents
incident-triage query --limit 20

# Filter by status
incident-triage query --status active
incident-triage query --status resolved

# Filter by severity
incident-triage query --severity critical

# Filter by time
incident-triage query --since 7d --limit 50
incident-triage query --since 24h

# Show detailed information
incident-triage query --id inc-123 --details

# JSON output
incident-triage query --search "api error" --output json
```

**Flags**:
- `--id` - Incident ID to retrieve
- `--fingerprint` - Alert fingerprint to search
- `--search` - Text search query (uses similarity search)
- `--status` - Filter by status (active, resolved, etc.)
- `--severity` - Filter by severity (critical, high, medium, low)
- `--since` - Filter by time (e.g., 24h, 7d, 30d)
- `--limit, -n` - Maximum number of results (default: 10)
- `--details, -d` - Show detailed information
- `--output, -o` - Output format (text, json)

**Output Formats**:

*Table view (default)*:
```
ID           TITLE                      STATUS    SEVERITY  CREATED            AGE
inc-001      High API Error Rate        resolved  critical  2024-01-13 10:30  2 days
inc-002      Database Timeout           active    high      2024-01-15 09:15  3h
```

*Detailed view (--details)*:
```
═══════════════════════════════════════════════════════════════
INCIDENT: inc-001
═══════════════════════════════════════════════════════════════

Title:       High API Error Rate
Status:      resolved
Severity:    critical
Fingerprint: api-error-rate-critical
Created:     2024-01-13T10:30:00Z
Resolved:    2024-01-13T12:45:00Z
Duration:    2h 15m
Tags:        api, critical, database

Description:
API experiencing 5% error rate, exceeding threshold of 1%

Root Cause:
  Database connection pool exhausted (confidence: 85%)

Resolution:
Increased database connection pool from 10 to 50 connections
```

### `export` - Export Incidents

Export incidents to various file formats for analysis or backup.

**Usage**:
```bash
# Export all incidents to JSON
incident-triage export --output incidents.json

# Export last 7 days to CSV
incident-triage export --since 7d --format csv --output incidents.csv

# Export only resolved incidents
incident-triage export --status resolved --output resolved.json

# Export critical incidents
incident-triage export --severity critical --output critical.json

# Include all fields (not just summary)
incident-triage export --all --output full-export.json

# JSON Lines format (one incident per line)
incident-triage export --format jsonl --output incidents.jsonl
```

**Flags**:
- `--output, -o` - Output file (required)
- `--format, -f` - Export format (json, jsonl, csv)
- `--since` - Export incidents since duration
- `--status` - Filter by status
- `--severity` - Filter by severity
- `--all` - Include all fields (default: summary only)

**Export Formats**:

*JSON*:
```json
[
  {
    "id": "inc-001",
    "title": "High API Error Rate",
    "status": "resolved",
    "severity": "critical",
    "root_cause": "Database connection pool exhausted",
    "resolution": "Increased pool size",
    "duration": "2h15m"
  }
]
```

*CSV*:
```csv
ID,Title,Status,Severity,Created,Resolved,Duration,RootCause,Resolution
inc-001,High API Error Rate,resolved,critical,2024-01-13T10:30:00Z,2024-01-13T12:45:00Z,2h15m,Database pool exhausted,Increased pool size
```

### `test-llm` - Test LLM Providers

Test connectivity and functionality of configured LLM providers.

**Usage**:
```bash
# Test all configured providers
incident-triage test-llm

# Test specific provider
incident-triage test-llm --provider openai

# Test with custom timeout
incident-triage test-llm --timeout 30s

# Verbose output
incident-triage test-llm --verbose
```

**Flags**:
- `--provider` - Specific provider to test (default: test all)
- `--timeout` - Test timeout (default: 30s)

**Tests Performed**:
1. Health check (API key validation)
2. Completion test (simple prompt)
3. Embedding test (if supported)
4. Performance measurement

**Example Output**:
```
═══════════════════════════════════════════════════════════════
                LLM PROVIDER CONNECTION TEST
═══════════════════════════════════════════════════════════════

Testing provider: openai (openai)
─────────────────────────────────────────────────────────────
1. Health check... ✓ Passed (234ms)
2. Completion test... ✓ Passed (1.2s)
3. Embedding test... ✓ Passed (456ms)

Testing provider: ollama (ollama)
─────────────────────────────────────────────────────────────
1. Health check... ✓ Passed (12ms)
2. Completion test... ✓ Passed (2.4s)
3. Embedding test... ✓ Passed (156ms)

═══════════════════════════════════════════════════════════════
✓ All tests passed
```

### `version` - Version Information

Display version and build information.

**Usage**:
```bash
incident-triage version
```

**Output**:
```
Incident Triage Assistant
Version:    v1.0.0
Git Commit: abc123def
Build Date: 2024-01-15_10:30:00
```

## Global Flags

These flags work with all commands:

- `--config` - Config file path (default: ./config.yaml or ~/.incident-triage/config.yaml)
- `--verbose, -v` - Verbose output
- `--output, -o` - Output format (text, json, markdown, slack)

## Configuration

The CLI reads configuration from:

1. Config file specified with `--config`
2. `./config.yaml` (current directory)
3. `~/.incident-triage/config.yaml` (home directory)
4. Environment variables (prefix: `TRIAGE_`)

**Example config.yaml**:
```yaml
llm:
  providers:
    - name: openai
      type: openai
      api_key: ${OPENAI_API_KEY}
      model: gpt-3.5-turbo
      embedding_model: text-embedding-ada-002
      enabled: true

observability:
  prometheus_url: http://localhost:9090
  loki_url: http://localhost:3100

storage:
  type: sqlite
  path: ./data/incidents.db

triage:
  max_processing_time: 60s
  enable_similarity_search: true
  similar_incident_limit: 5
```

**Environment Variables**:
```bash
# LLM Configuration
export OPENAI_API_KEY="sk-..."
export ANTHROPIC_API_KEY="..."

# Observability
export TRIAGE_OBSERVABILITY_PROMETHEUS_URL="http://localhost:9090"
export TRIAGE_OBSERVABILITY_LOKI_URL="http://localhost:3100"

# Storage
export TRIAGE_STORAGE_PATH="./data/incidents.db"
```

## Examples

### Analyze Alert from File

```bash
# Basic analysis
incident-triage analyze --file examples/alerts/high-error-rate.json

# With verbose output
incident-triage analyze --file examples/alerts/high-error-rate.json --verbose

# Output as JSON
incident-triage analyze --file examples/alerts/high-error-rate.json --output json > report.json
```

### Analyze Alert from AlertManager Webhook

```bash
# Receive webhook and analyze
curl -X POST http://alertmanager:9093/... | incident-triage analyze --stdin
```

### Query Past Incidents

```bash
# Find similar incidents to current issue
incident-triage query --search "database connection timeout"

# List recent critical incidents
incident-triage query --severity critical --since 24h

# Get full details of specific incident
incident-triage query --id inc-123 --details
```

### Export for Analysis

```bash
# Export last month to CSV for analysis
incident-triage export --since 30d --format csv --output monthly-report.csv

# Export resolved incidents for learning
incident-triage export --status resolved --all --output knowledge-base.json
```

### Daily Workflow

```bash
# 1. Check active incidents
incident-triage query --status active

# 2. Analyze new alert
incident-triage analyze --file new-alert.json

# 3. Update incident after resolution
# (Use API or manually update database)

# 4. Export weekly report
incident-triage export --since 7d --format csv --output weekly-report.csv
```

## Output Formats

### Text (Human-Readable)

Default format for terminal output with colors and formatting.

### JSON

Structured data for programmatic processing:
```bash
incident-triage analyze --file alert.json --output json | jq '.root_cause_hypothesis'
```

### Markdown

For documentation and reports:
```bash
incident-triage analyze --file alert.json --output markdown > incident-report.md
```

### Slack

Formatted for Slack notifications:
```bash
MESSAGE=$(incident-triage analyze --file alert.json --output slack)
curl -X POST $SLACK_WEBHOOK -d "{\"text\": \"$MESSAGE\"}"
```

## Building

```bash
# Build CLI binary
make build-cli

# Install to GOPATH/bin
make install

# Build with version info
go build -ldflags "-X main.Version=v1.0.0" -o bin/incident-triage-cli ./cmd/cli
```

## Testing

```bash
# Analyze example alert
./bin/incident-triage-cli analyze --file examples/alerts/high-error-rate.json

# Test LLM connection
./bin/incident-triage-cli test-llm

# Query (empty database initially)
./bin/incident-triage-cli query --limit 10
```

## Troubleshooting

### "Config file not found"

Create a config file or use `--config` flag:
```bash
cp configs/config.yaml.example config.yaml
incident-triage analyze --config ./config.yaml --file alert.json
```

### "LLM provider unavailable"

1. Check API keys in config
2. Test connectivity: `incident-triage test-llm`
3. Verify network access

### "No incidents found"

Database is empty. Analyze some alerts first:
```bash
incident-triage analyze --file examples/alerts/high-error-rate.json
incident-triage query --limit 10
```

### "Similarity search failed"

1. Ensure embedding model is configured
2. Check LLM provider has embedding support
3. Historical incidents need embeddings

## See Also

- [Triage Engine README](../triage/README.md)
- [Configuration Guide](../../docs/configuration.md)
- [API Documentation](../../docs/api.md)
- [Phase 7 Completion](../../PHASE_7_COMPLETE.md)

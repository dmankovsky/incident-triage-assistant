# Phase 7: CLI Tool - COMPLETE ✅

## Summary

Phase 7 (CLI Tool) has been successfully implemented! The system now has a comprehensive command-line interface for analyzing alerts, querying past incidents, and managing the triage system.

## What Was Built

### 1. Main Entrypoint (`cmd/cli/main.go`)

Simple main function that delegates to the CLI package.

**Features**:
- ✅ Version information injection at build time
- ✅ Clean error handling
- ✅ Exit code management

### 2. Command Framework (`internal/cli/commands.go`)

Root command setup using Cobra framework.

**Features**:
- ✅ Global flags (config, verbose, output format)
- ✅ Configuration loading from YAML and environment variables
- ✅ Subcommand registration
- ✅ Version command
- ✅ Help system

**Global Flags**:
- `--config` - Config file path
- `--verbose, -v` - Verbose output
- `--output, -o` - Output format (text, json, markdown, slack)

### 3. Analyze Command (`internal/cli/analyze.go`)

Main command for analyzing alerts.

**Features**:
- ✅ Read alerts from file or stdin
- ✅ Full triage pipeline execution
- ✅ Multiple output formats
- ✅ Optional database persistence (`--no-save`)
- ✅ Skip enrichment for faster analysis (`--no-enrich`)
- ✅ Configurable timeout
- ✅ Component initialization and cleanup
- ✅ Verbose progress reporting

**Usage Examples**:
```bash
# Analyze from file
incident-triage analyze --file alert.json

# Analyze from stdin
cat alert.json | incident-triage analyze --stdin

# JSON output
incident-triage analyze --file alert.json --output json

# Fast analysis (no enrichment)
incident-triage analyze --file alert.json --no-enrich

# Don't save to database
incident-triage analyze --file alert.json --no-save
```

### 4. Query Command (`internal/cli/query.go`)

Search and retrieve past incidents.

**Features**:
- ✅ Query by ID
- ✅ Query by fingerprint
- ✅ Text-based similarity search
- ✅ List incidents with filters
- ✅ Status filtering (active, resolved)
- ✅ Severity filtering (critical, high, medium, low)
- ✅ Time-based filtering (--since 7d, 24h, etc.)
- ✅ Detailed vs. summary views
- ✅ Table output with aligned columns
- ✅ JSON output for programmatic use

**Query Modes**:
```bash
# Get by ID
incident-triage query --id inc-123

# Find by fingerprint
incident-triage query --fingerprint abc123

# Text search (similarity)
incident-triage query --search "database timeout"

# List with filters
incident-triage query --severity critical --since 7d --limit 20

# Detailed view
incident-triage query --id inc-123 --details
```

**Output Formats**:
- Table view (concise list)
- Detailed view (full incident information)
- JSON (structured data)

### 5. Export Command (`internal/cli/export.go`)

Export incidents to various file formats.

**Features**:
- ✅ Export to JSON (array)
- ✅ Export to JSON Lines (one per line)
- ✅ Export to CSV
- ✅ Filter by status, severity, time
- ✅ Summary vs. full export (`--all`)
- ✅ Progress reporting

**Export Formats**:
```bash
# JSON array
incident-triage export --output incidents.json

# JSON Lines
incident-triage export --format jsonl --output incidents.jsonl

# CSV for spreadsheets
incident-triage export --format csv --output incidents.csv

# Filtered export
incident-triage export --status resolved --since 30d --output monthly.csv
```

**CSV Fields**:
- ID, Title, Status, Severity
- Created, Updated, Resolved, Duration
- Fingerprint, RootCause, Resolution, Tags

### 6. Test LLM Command (`internal/cli/test_llm.go`)

Test LLM provider connectivity.

**Features**:
- ✅ Test all configured providers
- ✅ Test specific provider
- ✅ Health check test
- ✅ Completion test
- ✅ Embedding test (if supported)
- ✅ Performance measurement
- ✅ Clear pass/fail reporting

**Tests Performed**:
```
1. Health check... ✓ Passed (234ms)
2. Completion test... ✓ Passed (1.2s)
3. Embedding test... ✓ Passed (456ms)
```

### 7. Example Alerts (`examples/alerts/`)

Sample alert files for testing.

**Files Created**:
- `high-error-rate.json` - Critical API error rate alert
- `database-timeout.json` - High severity database timeout

**Format**:
```json
{
  "status": "firing",
  "labels": {
    "alertname": "HighAPIErrorRate",
    "severity": "critical",
    "service": "api"
  },
  "annotations": {
    "summary": "API Error Rate Above 5%",
    "description": "..."
  },
  "startsAt": "2024-01-15T10:25:00Z"
}
```

### 8. Documentation (`internal/cli/README.md`)

Comprehensive CLI documentation.

**Sections**:
- Command reference
- Usage examples
- Configuration guide
- Output format examples
- Troubleshooting guide
- Daily workflow examples

## File Summary

```
cmd/cli/
└── main.go                    ✅ CLI entrypoint (23 lines)

internal/cli/
├── commands.go                ✅ Root command (109 lines)
├── analyze.go                 ✅ Analyze command (240 lines)
├── query.go                   ✅ Query command (360 lines)
├── export.go                  ✅ Export command (265 lines)
├── test_llm.go                ✅ Test LLM command (145 lines)
└── README.md                  ✅ Documentation (600 lines)

examples/alerts/
├── high-error-rate.json       ✅ Example alert
└── database-timeout.json      ✅ Example alert
```

**Total**: ~1,742 lines of code + documentation

## Key Capabilities

### 1. Complete Alert Analysis

```bash
# Analyze alert and get comprehensive report
incident-triage analyze --file examples/alerts/high-error-rate.json

# Output:
═══════════════════════════════════════════════════════════════
              INCIDENT TRIAGE REPORT
═══════════════════════════════════════════════════════════════

ALERT SUMMARY
─────────────────────────────────────────────────────────────
Incident ID:    inc-alert-high-api
Alert Name:     HighAPIErrorRate
Severity:       CRITICAL
Service:        api
...

ROOT CAUSE ANALYSIS
─────────────────────────────────────────────────────────────
Hypothesis:     Database connection pool exhausted
Confidence:     85%
...
```

### 2. Flexible Querying

```bash
# Table view
incident-triage query --limit 10

ID           TITLE                      STATUS    SEVERITY  AGE
inc-001      High API Error Rate        resolved  critical  2d
inc-002      Database Timeout           active    high      3h

# Search by text
incident-triage query --search "database" --limit 5

Found 3 matching incident(s):

1. Database Connection Pool Exhausted (92% similar)
   ID: inc-001
   Resolution: Increased pool size to 50

2. Database Timeout (85% similar)
   ID: inc-003
   Resolution: Added connection retry logic
```

### 3. Data Export

```bash
# Export to CSV
incident-triage export --since 30d --format csv --output monthly.csv

✓ Exported 45 incident(s) to monthly.csv

# CSV can be opened in Excel, imported to databases, etc.
```

### 4. Provider Testing

```bash
# Test all LLM providers
incident-triage test-llm

═══════════════════════════════════════════════════════════════
                LLM PROVIDER CONNECTION TEST
═══════════════════════════════════════════════════════════════

Testing provider: openai (openai)
─────────────────────────────────────────────────────────────
1. Health check... ✓ Passed (234ms)
2. Completion test... ✓ Passed (1.2s)
3. Embedding test... ✓ Passed (456ms)

✓ All tests passed
```

## Configuration

### Config File

**Location Priority**:
1. `--config` flag
2. `./config.yaml`
3. `~/.incident-triage/config.yaml`
4. Environment variables

**Example**:
```yaml
llm:
  providers:
    - name: openai
      type: openai
      api_key: ${OPENAI_API_KEY}
      model: gpt-3.5-turbo
      embedding_model: text-embedding-ada-002

observability:
  prometheus_url: http://localhost:9090
  loki_url: http://localhost:3100

storage:
  type: sqlite
  path: ./data/incidents.db

triage:
  max_processing_time: 60s
  enable_similarity_search: true
```

### Environment Variables

```bash
# LLM
export OPENAI_API_KEY="sk-..."
export TRIAGE_LLM_MODEL="gpt-3.5-turbo"

# Observability
export TRIAGE_OBSERVABILITY_PROMETHEUS_URL="http://localhost:9090"
export TRIAGE_OBSERVABILITY_LOKI_URL="http://localhost:3100"

# Storage
export TRIAGE_STORAGE_PATH="./data/incidents.db"
```

## Building

### Build CLI

```bash
# Using Makefile
make build-cli

# Manual build
go build -o bin/incident-triage-cli ./cmd/cli

# With version info
go build -ldflags "-X main.Version=v1.0.0 -X main.GitCommit=abc123" \
  -o bin/incident-triage-cli ./cmd/cli
```

### Install

```bash
# Install to GOPATH/bin
make install

# Or manually
cp bin/incident-triage-cli ~/bin/
```

## Usage Examples

### Daily Workflow

```bash
# Morning: Check active incidents
incident-triage query --status active

# New alert arrives
incident-triage analyze --file new-alert.json --verbose

# Search for similar past incidents
incident-triage query --search "api timeout" --limit 5

# After resolution, export weekly report
incident-triage export --since 7d --format csv --output weekly.csv
```

### Automation Scripts

```bash
#!/bin/bash
# analyze-alerts.sh - Process alerts from AlertManager

# Receive webhook and analyze
curl -s http://alertmanager:9093/api/v2/alerts | \
  jq -r '.[] | @json' | \
  while read alert; do
    echo "$alert" | incident-triage analyze --stdin --output json >> reports/
  done
```

### Incident Response

```bash
# 1. Analyze new alert
incident-triage analyze --file alert.json

# 2. Find similar past incidents
FINGERPRINT=$(jq -r '.fingerprint' alert.json)
incident-triage query --fingerprint "$FINGERPRINT"

# 3. Get detailed resolution steps
incident-triage query --search "$(jq -r '.labels.alertname' alert.json)" --details

# 4. Export for post-mortem
incident-triage export --since 1d --all --output incident-report.json
```

### Integration with Other Tools

```bash
# Send to Slack
MESSAGE=$(incident-triage analyze --file alert.json --output slack)
curl -X POST "$SLACK_WEBHOOK" -d "{\"text\": \"$MESSAGE\"}"

# Create Jira ticket
REPORT=$(incident-triage analyze --file alert.json --output json)
./create-jira-ticket.sh "$REPORT"

# Email report
incident-triage analyze --file alert.json --output markdown | \
  mail -s "Incident Report" oncall@company.com
```

## Output Formats

### Text (Default)

Human-readable terminal output with formatting:
```
═══════════════════════════════════════════════════════════════
              INCIDENT TRIAGE REPORT
═══════════════════════════════════════════════════════════════
[Formatted report with sections, tables, colors]
```

### JSON

Structured data for programmatic use:
```json
{
  "id": "report-123",
  "incident_id": "inc-123",
  "root_cause_hypothesis": "Database pool exhausted",
  "confidence": 0.85,
  "similar_incidents": [...],
  "recommendations": [...]
}
```

### Markdown

For documentation and reports:
```markdown
# Incident Triage Report

## Alert Summary
- **Incident ID**: inc-123
- **Severity**: CRITICAL
...

## Root Cause Analysis
**Hypothesis**: Database connection pool exhausted
...
```

### Slack

Formatted for Slack messages:
```
🔴 *INCIDENT TRIAGE REPORT*

*Alert:* HighAPIErrorRate
*Severity:* `CRITICAL` | *Service:* api

*Root Cause Hypothesis* (85% confidence):
> Database connection pool exhausted

*Recommended Action:*
• Increase database connection pool size
```

## Testing

### Test CLI Commands

```bash
# Test analyze command
./bin/incident-triage-cli analyze --file examples/alerts/high-error-rate.json

# Test query command
./bin/incident-triage-cli query --limit 5

# Test export command
./bin/incident-triage-cli export --output /tmp/test-export.json

# Test LLM providers
./bin/incident-triage-cli test-llm

# Test help
./bin/incident-triage-cli --help
./bin/incident-triage-cli analyze --help
```

### Integration Testing

```bash
# End-to-end test
./bin/incident-triage-cli analyze --file examples/alerts/high-error-rate.json
INCIDENT_ID=$(incident-triage query --limit 1 --output json | jq -r '.[0].id')
./bin/incident-triage-cli query --id "$INCIDENT_ID" --details
./bin/incident-triage-cli export --output /tmp/export.json
```

## Troubleshooting

### Common Issues

**"Config file not found"**
```bash
# Create config file
cp configs/config.yaml.example config.yaml

# Or specify path
incident-triage analyze --config ./config.yaml --file alert.json
```

**"LLM provider unavailable"**
```bash
# Test connectivity
incident-triage test-llm

# Check API keys
grep api_key config.yaml

# Verify environment variables
echo $OPENAI_API_KEY
```

**"No incidents found"**
```bash
# Database is empty - analyze some alerts first
incident-triage analyze --file examples/alerts/high-error-rate.json
incident-triage analyze --file examples/alerts/database-timeout.json

# Now query will work
incident-triage query --limit 10
```

**"Similarity search failed"**
```bash
# Ensure LLM has embedding support
incident-triage test-llm --provider openai

# Check embedding model in config
grep embedding_model config.yaml

# Historical incidents need embeddings
# (automatically created when analyzing)
```

## Completion Checklist

- [x] CLI entrypoint implementation
- [x] Root command with Cobra
- [x] Global flags (config, verbose, output)
- [x] Analyze command (file, stdin, multiple formats)
- [x] Query command (ID, fingerprint, search, list)
- [x] Export command (JSON, JSONL, CSV)
- [x] Test LLM command (health, completion, embedding)
- [x] Version command
- [x] Configuration loading (YAML + env vars)
- [x] Output formatters (text, JSON, markdown, slack)
- [x] Table output with alignment
- [x] Error handling and exit codes
- [x] Example alert files
- [x] Comprehensive documentation
- [x] Makefile integration

---

**Phase 7: COMPLETE** ✅

**Total Project Progress**: ~75% (Phases 1-7 of 10)

**Files Created**: 8 files (~1,742 LOC)

**Next**: Phase 8 - HTTP Server (REST API and webhooks)

**Remaining to MVP**: Phases 8-10 (Server + Documentation + Deployment)

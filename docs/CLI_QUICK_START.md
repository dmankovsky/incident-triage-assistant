# CLI Quick Start Guide

Get started with the Incident Triage Assistant CLI in 5 minutes.

## Prerequisites

- Go 1.21 or later
- OpenAI API key (or other LLM provider)
- Optional: Prometheus and Loki for enrichment

## Installation

### Option 1: Build from Source

```bash
# Clone repository
cd ~/incident-triage-assistant

# Build CLI
make build-cli

# Binary created at: bin/incident-triage-cli
```

### Option 2: Install to GOPATH

```bash
# Build and install
make install

# Now available as: incident-triage
```

## Configuration

### Create Config File

```bash
# Copy example config
cp configs/config.yaml.example config.yaml

# Edit with your settings
nano config.yaml
```

### Minimal Configuration

```yaml
llm:
  providers:
    - name: openai
      type: openai
      api_key: ${OPENAI_API_KEY}
      model: gpt-3.5-turbo
      embedding_model: text-embedding-ada-002
      enabled: true

storage:
  type: sqlite
  path: ./data/incidents.db

triage:
  max_processing_time: 60s
  enable_similarity_search: true
```

### Set Environment Variables

```bash
export OPENAI_API_KEY="sk-your-api-key-here"
```

## Basic Usage

### 1. Analyze Your First Alert

```bash
# Use provided example
./bin/incident-triage-cli analyze \
  --file examples/alerts/high-error-rate.json

# Output: Comprehensive triage report
═══════════════════════════════════════════════════════════════
              INCIDENT TRIAGE REPORT
═══════════════════════════════════════════════════════════════

ALERT SUMMARY
─────────────────────────────────────────────────────────────
Incident ID:    inc-alert-high-api
Alert Name:     HighAPIErrorRate
Severity:       CRITICAL
...
```

### 2. Create Your Own Alert

Create `my-alert.json`:
```json
{
  "status": "firing",
  "labels": {
    "alertname": "MyAlert",
    "severity": "high",
    "service": "myapp"
  },
  "annotations": {
    "summary": "My alert summary",
    "description": "Detailed description of the issue"
  },
  "startsAt": "2024-01-15T10:00:00Z"
}
```

Analyze it:
```bash
./bin/incident-triage-cli analyze --file my-alert.json
```

### 3. Query Past Incidents

```bash
# List recent incidents
./bin/incident-triage-cli query --limit 10

# Output: Table of incidents
ID           TITLE                      STATUS    SEVERITY  AGE
inc-001      High API Error Rate        resolved  critical  2d
inc-002      Database Timeout           active    high      3h
```

### 4. Get Incident Details

```bash
# Get full details
./bin/incident-triage-cli query --id inc-001 --details
```

### 5. Search by Text

```bash
# Find similar incidents
./bin/incident-triage-cli query --search "database timeout"

# Output: Similarity-ranked results
Found 3 matching incident(s):

1. Database Connection Pool Exhausted (92% similar)
   ID: inc-001
   Root Cause: Pool size too small
   Resolution: Increased pool from 10 to 50
```

### 6. Export Data

```bash
# Export to CSV
./bin/incident-triage-cli export \
  --since 7d \
  --format csv \
  --output weekly-report.csv

# Export to JSON
./bin/incident-triage-cli export \
  --output all-incidents.json
```

### 7. Test LLM Connection

```bash
# Test all providers
./bin/incident-triage-cli test-llm

# Output:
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

## Advanced Usage

### Different Output Formats

```bash
# JSON output
./bin/incident-triage-cli analyze \
  --file alert.json \
  --output json > report.json

# Markdown output
./bin/incident-triage-cli analyze \
  --file alert.json \
  --output markdown > report.md

# Slack format
./bin/incident-triage-cli analyze \
  --file alert.json \
  --output slack
```

### Fast Analysis (Skip Enrichment)

```bash
# Skip metric and log enrichment for faster results
./bin/incident-triage-cli analyze \
  --file alert.json \
  --no-enrich
```

### Analyze from Stdin

```bash
# Pipe alert data
cat alert.json | ./bin/incident-triage-cli analyze --stdin

# From curl
curl -s http://alertmanager/api/alerts | \
  jq '.[0]' | \
  ./bin/incident-triage-cli analyze --stdin
```

### Filter Queries

```bash
# Active incidents only
./bin/incident-triage-cli query --status active

# Critical incidents from last 24h
./bin/incident-triage-cli query \
  --severity critical \
  --since 24h

# Resolved incidents
./bin/incident-triage-cli query --status resolved --limit 20
```

### Export with Filters

```bash
# Export only critical incidents
./bin/incident-triage-cli export \
  --severity critical \
  --output critical-incidents.json

# Export last month to CSV
./bin/incident-triage-cli export \
  --since 30d \
  --format csv \
  --output monthly-report.csv
```

## Common Workflows

### Morning Incident Review

```bash
#!/bin/bash
# morning-review.sh

# Check active incidents
echo "=== Active Incidents ==="
incident-triage query --status active

# Check incidents from last 24h
echo -e "\n=== Last 24 Hours ==="
incident-triage query --since 24h --limit 20
```

### Analyze and Notify

```bash
#!/bin/bash
# analyze-and-notify.sh

ALERT_FILE=$1

# Analyze
REPORT=$(incident-triage analyze \
  --file "$ALERT_FILE" \
  --output slack)

# Send to Slack
curl -X POST "$SLACK_WEBHOOK" \
  -H 'Content-Type: application/json' \
  -d "{\"text\": \"$REPORT\"}"
```

### Weekly Report

```bash
#!/bin/bash
# weekly-report.sh

DATE=$(date +%Y-%m-%d)

# Export incidents
incident-triage export \
  --since 7d \
  --format csv \
  --output "reports/weekly-$DATE.csv"

# Email report
mail -s "Weekly Incident Report" \
  -a "reports/weekly-$DATE.csv" \
  team@company.com < /dev/null
```

## Troubleshooting

### "Config file not found"

```bash
# Create config file
cp configs/config.yaml.example config.yaml

# Or specify path
incident-triage analyze \
  --config /path/to/config.yaml \
  --file alert.json
```

### "LLM provider unavailable"

```bash
# Check API key
echo $OPENAI_API_KEY

# Test connection
incident-triage test-llm

# Check config
cat config.yaml | grep api_key
```

### "No incidents found"

```bash
# Database is empty - analyze some alerts first
incident-triage analyze --file examples/alerts/high-error-rate.json
incident-triage analyze --file examples/alerts/database-timeout.json

# Now query will work
incident-triage query --limit 10
```

### Slow Analysis

```bash
# Skip enrichment for faster results
incident-triage analyze \
  --file alert.json \
  --no-enrich

# Disable similarity search in config
# (or use --no-enrich which skips it)
```

## Next Steps

1. **Read Full Documentation**: See `internal/cli/README.md`
2. **Configure Observability**: Connect Prometheus and Loki for enrichment
3. **Build Historical Data**: Analyze past alerts to build knowledge base
4. **Automate**: Create scripts for your incident response workflow
5. **Integrate**: Connect with Slack, Jira, PagerDuty, etc.

## Getting Help

```bash
# General help
incident-triage --help

# Command-specific help
incident-triage analyze --help
incident-triage query --help
incident-triage export --help

# Version information
incident-triage version
```

## Resources

- [CLI README](../internal/cli/README.md) - Complete CLI reference
- [Configuration Guide](../docs/configuration.md) - Detailed config options
- [Triage Engine](../internal/triage/README.md) - How analysis works
- [Phase 7 Complete](../PHASE_7_COMPLETE.md) - Implementation details

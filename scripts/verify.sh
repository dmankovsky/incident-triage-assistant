#!/bin/bash
#
# Verification script - checks project setup
#

echo "🔍 Verifying Incident Triage Assistant Setup"
echo ""

# Color codes
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

check_pass() {
    echo -e "${GREEN}✓${NC} $1"
}

check_fail() {
    echo -e "${RED}✗${NC} $1"
}

check_warn() {
    echo -e "${YELLOW}⚠${NC} $1"
}

# Check Go installation
echo "Checking prerequisites..."
if command -v go &> /dev/null; then
    GO_VERSION=$(go version | awk '{print $3}')
    check_pass "Go installed: $GO_VERSION"
else
    check_fail "Go not installed"
    exit 1
fi

# Check Go version
REQUIRED_GO_VERSION="go1.21"
CURRENT_GO_VERSION=$(go version | awk '{print $3}')
if [[ "$CURRENT_GO_VERSION" > "$REQUIRED_GO_VERSION" ]] || [[ "$CURRENT_GO_VERSION" == "$REQUIRED_GO_VERSION" ]]; then
    check_pass "Go version OK (>= 1.21)"
else
    check_warn "Go version $CURRENT_GO_VERSION (recommended: >= 1.21)"
fi

# Check directory structure
echo ""
echo "Checking project structure..."

EXPECTED_DIRS=(
    "cmd"
    "internal/alert"
    "internal/logs"
    "internal/llm"
    "internal/triage"
    "internal/config"
    "pkg/metrics"
    "pkg/errors"
    "configs"
    "scripts"
)

for dir in "${EXPECTED_DIRS[@]}"; do
    if [ -d "$dir" ]; then
        check_pass "Directory exists: $dir"
    else
        check_fail "Directory missing: $dir"
    fi
done

# Check key files
echo ""
echo "Checking key files..."

EXPECTED_FILES=(
    "go.mod"
    "Makefile"
    "README.md"
    "IMPLEMENTATION_GUIDE.md"
    "configs/config.yaml.example"
    "internal/llm/provider.go"
    "internal/llm/router.go"
    "pkg/metrics/client.go"
    "internal/logs/loki.go"
)

for file in "${EXPECTED_FILES[@]}"; do
    if [ -f "$file" ]; then
        check_pass "File exists: $file"
    else
        check_fail "File missing: $file"
    fi
done

# Check dependencies
echo ""
echo "Checking Go dependencies..."
if go mod verify &> /dev/null; then
    check_pass "Go modules verified"
else
    check_warn "Go modules need downloading (run: go mod download)"
fi

# Count Go files
GO_FILE_COUNT=$(find . -name "*.go" -not -path "./vendor/*" | wc -l | tr -d ' ')
echo ""
echo "Project statistics:"
echo "  Go files: $GO_FILE_COUNT"
echo "  Packages: $(find ./internal ./pkg -name "*.go" -exec dirname {} \; | sort -u | wc -l | tr -d ' ')"

# Check for implementation status
echo ""
echo "Implementation status:"

if [ -f "cmd/server/main.go" ]; then
    check_pass "Server entrypoint implemented"
else
    check_warn "Server entrypoint not yet implemented (Phase 8)"
fi

if [ -f "cmd/cli/main.go" ]; then
    check_pass "CLI entrypoint implemented"
else
    check_warn "CLI entrypoint not yet implemented (Phase 7)"
fi

if [ -f "internal/storage/interface.go" ]; then
    check_pass "Storage layer defined"
else
    check_warn "Storage layer not yet implemented (Phase 4 - NEXT)"
fi

if [ -f "internal/similarity/embedder.go" ]; then
    check_pass "Similarity search implemented"
else
    check_warn "Similarity search not yet implemented (Phase 5)"
fi

if [ -f "internal/triage/engine.go" ]; then
    check_pass "Triage engine implemented"
else
    check_warn "Triage engine not yet implemented (Phase 6)"
fi

# Summary
echo ""
echo "============================================"
echo "Summary:"
echo "  ✅ Phases 1-3: Complete"
echo "  🔄 Phases 4-10: In progress"
echo ""
echo "Next steps:"
echo "  1. Review IMPLEMENTATION_GUIDE.md"
echo "  2. Implement Phase 4 (Storage Layer)"
echo "  3. Run: make test (when tests are added)"
echo "============================================"


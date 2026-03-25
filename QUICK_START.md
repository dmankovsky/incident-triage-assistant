# Quick Start Guide

## 🎯 Get Started in 5 Minutes

### Step 1: Verify Setup (30 seconds)

```bash
cd ~/incident-triage-assistant
./scripts/verify.sh
```

This checks that all foundational components are in place.

### Step 2: Download Dependencies (1-2 minutes)

```bash
make deps
```

This downloads all required Go packages.

### Step 3: Configure (2 minutes)

1. Copy the example config:
   ```bash
   cp configs/config.yaml.example configs/config.yaml
   ```

2. Add your OpenAI API key:
   ```bash
   export OPENAI_API_KEY="sk-your-api-key-here"
   ```

   Or edit `configs/config.yaml` directly:
   ```yaml
   llm:
     providers:
       - name: "openai"
         api_key: "sk-your-api-key-here"
   ```

### Step 4: What's Next?

Since the project is ~35% complete (Phases 1-3), you need to implement the remaining phases:

#### Option A: Implement Everything (Full MVP)
Follow `IMPLEMENTATION_GUIDE.md` to build:
- Phase 4: Storage Layer (~6 hours)
- Phase 5: Similarity Search (~6 hours)
- Phase 6: Core Engine (~8 hours)
- Phase 7: CLI Tool (~6 hours)
- Phase 8: HTTP Server (~8 hours)

**Total time to MVP**: ~30-40 hours

#### Option B: Quick Prototype (Minimal Viable)
Build a minimal working version:

1. **Phase 4: Storage (SQLite)** - Essential for persistence
2. **Phase 6: Core Engine** - Skip similarity search initially
3. **Phase 7: CLI Tool** - Just the `analyze` command
4. **Test**: Run analysis on example alerts

**Total time for prototype**: ~12-16 hours

## 📚 Key Files to Review

1. **README.md** - Project overview, architecture, features
2. **IMPLEMENTATION_GUIDE.md** - Step-by-step implementation instructions
3. **PROJECT_SUMMARY.md** - What's built, what's remaining, statistics
4. **configs/config.yaml.example** - All configuration options explained

## 🏗️ Architecture at a Glance

```
Alert Input
    ↓
Alert Parser (✅ Built)
    ↓
Enricher (✅ Built) ← Prometheus (✅) + Loki (✅)
    ↓
Embedder (⏳ TODO) ← LLM Router (✅)
    ↓
Similarity Search (⏳ TODO) ← Storage (⏳ TODO)
    ↓
LLM Analysis (✅ Built) ← Prompts (✅)
    ↓
Report Generator (⏳ TODO)
    ↓
Storage (⏳ TODO)
```

## 🔧 Available Make Commands

```bash
make help              # Show all commands
make deps              # Download dependencies
make build             # Build binaries (when cmd/ implemented)
make test              # Run tests (when implemented)
make lint              # Run linters
make clean             # Remove build artifacts
```

## 💡 Testing Current Implementation

### Test Alert Parser
```bash
# After implementing a test file
go test ./internal/alert/... -v
```

### Test LLM Integration
```bash
# Create a simple test
cat > test_llm.go << 'EOF'
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/yourusername/incident-triage-assistant/internal/config"
    "github.com/yourusername/incident-triage-assistant/internal/llm"
)

func main() {
    cfg := config.DefaultConfig()
    cfg.LLM.Providers = []config.LLMProvider{
        {
            Name:    "openai",
            Type:    "openai",
            APIKey:  os.Getenv("OPENAI_API_KEY"),
            Model:   "gpt-3.5-turbo",
            Enabled: true,
        },
    }

    router, err := llm.NewRouter(&cfg.LLM)
    if err != nil {
        log.Fatal(err)
    }

    resp, err := router.Complete(context.Background(), llm.CompletionRequest{
        Prompt:    "Say hello",
        MaxTokens: 10,
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("LLM Response:", resp.Text)
}
EOF

go run test_llm.go
```

### Test Prometheus Client
```bash
# Ensure Prometheus is running on localhost:9090
cat > test_prometheus.go << 'EOF'
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/yourusername/incident-triage-assistant/pkg/metrics"
)

func main() {
    client, err := metrics.NewClient("http://localhost:9090", 30*time.Second)
    if err != nil {
        log.Fatal(err)
    }

    // Simple query
    results, err := client.Query(context.Background(), "up")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Found %d results\n", len(results))
    for _, r := range results {
        fmt.Printf("Metric: %v, Value: %.2f\n", r.Metric, r.Value)
    }
}
EOF

go run test_prometheus.go
```

## 🎓 Learning Path

### Day 1: Understand What's Built
1. Read `README.md`
2. Review `PROJECT_SUMMARY.md`
3. Browse the implemented code in:
   - `internal/llm/` - LLM abstraction
   - `internal/alert/` - Alert processing
   - `internal/logs/` - Log correlation
   - `pkg/metrics/` - Prometheus client

### Day 2-3: Implement Storage (Phase 4)
1. Follow `IMPLEMENTATION_GUIDE.md` Phase 4
2. Create database schema
3. Implement SQLite storage
4. Test with example data

### Day 4-5: Implement Core Engine (Phase 6)
1. Skip Phase 5 initially (similarity can come later)
2. Build the triage pipeline
3. Integrate all components
4. Test end-to-end flow

### Day 6: Implement CLI (Phase 7)
1. Build basic CLI structure
2. Implement `analyze` command
3. Test with example alerts in `configs/alerts/`

### Day 7: Polish & Test
1. Add more tests
2. Fix bugs
3. Improve error handling
4. Document learnings

## 🆘 Common Questions

### Q: Do I need all the LLM providers?
**A**: No! Start with just OpenAI. You can add others later.

### Q: Can I use a local LLM instead of OpenAI?
**A**: Yes! Use Ollama or llama.cpp. Just configure it in `config.yaml`.

### Q: Do I need Prometheus and Loki running?
**A**: For a minimal prototype, you can make them optional. The enrichment step can be skipped if they're not available.

### Q: What if I just want to test the LLM integration?
**A**: You can build just the LLM components and test them independently (see testing examples above).

### Q: How do I know what to implement next?
**A**: Run `./scripts/verify.sh` - it shows what's missing and recommends next steps.

## 📊 Progress Tracking

Check your progress:
```bash
./scripts/verify.sh
```

This shows:
- ✅ What's complete
- ⚠️  What's missing
- 📈 Implementation statistics

## 🚀 Deployment Options

### Local Development
```bash
# After implementing server
make run-server
```

### Docker (Phase 10)
```bash
# After creating Dockerfile
make docker
docker run -p 8080:8080 incident-triage-assistant
```

### Kubernetes (Phase 10)
```bash
# After creating K8s manifests
kubectl apply -f deployments/kubernetes/
```

## 🔗 Resources

- **Go Documentation**: https://go.dev/doc/
- **Cobra (CLI)**: https://github.com/spf13/cobra
- **OpenAI API**: https://platform.openai.com/docs
- **Prometheus API**: https://prometheus.io/docs/prometheus/latest/querying/api/
- **Loki LogQL**: https://grafana.com/docs/loki/latest/logql/

## 💬 Next Steps After Reading This

1. ✅ Run `./scripts/verify.sh` to confirm setup
2. ✅ Review `IMPLEMENTATION_GUIDE.md` Phase 4
3. ✅ Create a branch: `git checkout -b phase-4-storage`
4. ✅ Start implementing storage layer
5. ✅ Test your changes
6. ✅ Move to next phase

---

**Remember**: This is a learning project. Take your time, understand each component, and build incrementally. The foundation (Phases 1-3) is solid - now it's time to bring it to life!

Good luck! 🎉

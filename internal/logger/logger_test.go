package logger_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/jasonsites/go-starter-kit/config"
	"github.com/jasonsites/go-starter-kit/internal/logger"
	"github.com/jasonsites/go-starter-kit/internal/requestctx"
)

func TestConcurrentIdentity(t *testing.T) {
	var out bytes.Buffer
	log := logger.New(&out, func() config.Logger { return config.Logger{Format: "json", Level: "info"} }).With("layer", "repository")
	var group sync.WaitGroup
	for i := range 50 {
		group.Go(func() {
			key := fmt.Sprint(i)
			ctx := requestctx.With(t.Context(), requestctx.Identity{TraceID: "trace" + key, TenantID: "tenant" + key, UserID: "user" + key})
			log.InfoContext(ctx, key)
		})
	}
	group.Wait()
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 50 {
		t.Fatalf("got %d records", len(lines))
	}
	for _, line := range lines {
		var record map[string]string
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatal(err)
		}
		key := record["msg"]
		if record["trace_id"] != "trace"+key || record["tenant_id"] != "tenant"+key || record["user_id"] != "user"+key || record["layer"] != "repository" {
			t.Fatal(line)
		}
	}
}

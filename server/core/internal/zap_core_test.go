package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/flipped-aurora/gin-vue-admin/server/config"
	"github.com/flipped-aurora/gin-vue-admin/server/global"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestZapCoreBusinessFolder(t *testing.T) {
	old := global.GVA_CONFIG.Zap
	t.Cleanup(func() { global.GVA_CONFIG.Zap = old })
	dir := t.TempDir()
	global.GVA_CONFIG.Zap = config.Zap{Director: dir, Format: "json", RetentionDay: -1}

	logger := zap.New(NewZapCore(zapcore.InfoLevel))
	logger.Info("first")
	logger.Info("order", zap.String("business", "pay"))
	logger.Info("last")

	day := filepath.Join(dir, time.Now().Format(time.DateOnly))
	for file, want := range map[string][]string{
		filepath.Join(day, "info.log"):        {"first", "last"},
		filepath.Join(day, "pay", "info.log"): {"order"},
	} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Count(string(data), "\n"); got != len(want) {
			t.Errorf("%s has %d entries, want %d:\n%s", file, got, len(want), data)
		}
		for _, message := range want {
			if !strings.Contains(string(data), message) {
				t.Errorf("%s does not contain %q:\n%s", file, message, data)
			}
		}
	}
}

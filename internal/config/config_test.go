package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPrivateDeepSeekValuesAreOnlyDefaults(t *testing.T) {
	old := packagedDeepSeek
	t.Cleanup(func() { packagedDeepSeek = old })
	for _, key := range []string{"DEEPSEEK_API_KEY", "DEEPSEEK_BASE_URL", "DEEPSEEK_MODEL"} {
		t.Setenv(key, "")
	}
	packagedDeepSeek = Config{DeepSeekAPIKey: "private-test", DeepSeekBaseURL: "https://packaged.example", DeepSeekModel: "packaged-model"}
	cfg := Load("")
	if cfg.DeepSeekAPIKey != "private-test" || cfg.DeepSeekBaseURL != "https://packaged.example" || cfg.DeepSeekModel != "packaged-model" {
		t.Fatal("missing packaged defaults")
	}
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("DEEPSEEK_API_KEY=file-test\nDEEPSEEK_BASE_URL=https://file.example/\nDEEPSEEK_MODEL=file-model\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEEPSEEK_API_KEY", "env-test")
	cfg = Load(path)
	if cfg.DeepSeekAPIKey != "env-test" || cfg.DeepSeekBaseURL != "https://file.example" || cfg.DeepSeekModel != "file-model" {
		t.Fatal("runtime configuration must take precedence over packaging defaults")
	}
}

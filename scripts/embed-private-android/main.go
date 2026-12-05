// embed-private-android writes temporary, Android-only configuration for a private build.
package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/pengstem/neromancer/internal/config"
	"github.com/pengstem/neromancer/internal/store"
)

func main() {
	cfg := config.Load(".env")
	if len(os.Args) > 2 {
		log.Fatal("usage: embed-private-android [fallback-vault.json]")
	}
	if cfg.DeepSeekAPIKey == "" && len(os.Args) == 2 {
		p := os.Args[1]
		if _, err := os.Stat(p); err != nil {
			log.Fatal("fallback vault does not exist")
		}
		st, err := store.Open(p)
		if err != nil {
			log.Fatal("cannot read fallback vault")
		}
		// This is a read-only lookup; do not call Close, which flushes the vault.
		for setting, dst := range map[string]*string{
			"deepseek_api_key":  &cfg.DeepSeekAPIKey,
			"deepseek_base_url": &cfg.DeepSeekBaseURL,
			"deepseek_model":    &cfg.DeepSeekModel,
		} {
			if value, err := st.GetSetting(setting); err == nil && strings.TrimSpace(value) != "" {
				*dst = strings.TrimSpace(value)
			}
		}
	}
	if cfg.DeepSeekAPIKey == "" {
		log.Fatal("no DeepSeek API key found; refusing to produce a private build")
	}
	const path = "internal/config/zz_local_android.go"
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		log.Fatal("cannot create temporary Android configuration (it may already exist)")
	}
	_, err = fmt.Fprintf(f, "// Local private build only.\npackage config\n\nfunc init() { packagedDeepSeek = Config{DeepSeekAPIKey: %q, DeepSeekBaseURL: %q, DeepSeekModel: %q} }\n", cfg.DeepSeekAPIKey, cfg.DeepSeekBaseURL, cfg.DeepSeekModel)
	closeErr := f.Close()
	if err != nil || closeErr != nil {
		_ = os.Remove(path)
		log.Fatal("cannot write temporary Android configuration")
	}
}

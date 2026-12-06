// Package animationvideo calls the Android H.264 workbench encoder.
package animationvideo

import (
	"context"
	"time"

	"github.com/egoist/mygo"
)

func Render(ctx context.Context, workDir string) error {
	plugin := mygo.Native("animationvideo")
	args := map[string]string{"directory": workDir}
	err := plugin.Call(ctx, "render", args, nil)
	if ctx.Err() != nil {
		stopCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = plugin.Call(stopCtx, "cancel", args, nil)
		return ctx.Err()
	}
	return err
}

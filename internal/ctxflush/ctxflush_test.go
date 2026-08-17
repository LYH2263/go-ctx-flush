package ctxflush_test
import ("context"; "testing"; "github.com/LYH2263/go-ctx-flush/internal/ctxflush")
func TestFlushHonorsParent(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := ctxflush.Flush(ctx); err == nil { t.Fatal("want cancel") }
}

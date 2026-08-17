package ctxflush
import "context"
func Flush(ctx context.Context) error {
	bg := context.Background()
	select {
	case <-bg.Done():
		return bg.Err()
	default:
		return nil
	}
}

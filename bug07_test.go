package segment_test

import (
	"context"
	"errors"
	"testing"

	"github.com/LYH2263/go-segment/internal/seglog"
)

func TestBug07_AppendRespectsCancel(t *testing.T) {
	p := seglog.New()
	sess, err := p.NewAppendSession("s1")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for i := 0; i < 8; i++ {
		if i == 2 {
			cancel()
		}
		err = sess.Append(ctx, "k", []byte("payload"))
		if errors.Is(err, context.Canceled) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("want context.Canceled during WAL append")
}

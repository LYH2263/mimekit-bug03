package mimekit

import (
	"context"
	"testing"

	"github.com/LYH2263/go-mimekit/internal/charset"
)

func TestBug03_MaterializeFailurePollutes(t *testing.T) {
	charset.ClearCache()
	orig := []byte("keep-me")
	p := &Part{
		Headers: Header{"Content-Type": {"text/plain; charset=x-unknown"}},
		RawBody: []byte{0xff, 0xfe, 0xfd},
		Body:    append([]byte(nil), orig...),
	}
	err := MaterializeBody(context.Background(), p)
	if err == nil {
		t.Fatal("expected charset error")
	}
	if string(p.Body) != string(orig) {
		t.Fatalf("failure polluted Body: %q", p.Body)
	}
	charset.ClearCache()
	// poison path: first fail should not install identity swallow for later
	p2 := &Part{
		Headers: Header{"Content-Type": {"text/plain; charset=x-unknown"}},
		RawBody: []byte{0xff, 0xfe, 0xfd},
		Body:    []byte("x"),
	}
	_ = MaterializeBody(context.Background(), p2)
	out, err2 := charset.Decode(context.Background(), []byte{0xff, 0xfe, 0xfd}, "x-unknown")
	if err2 == nil {
		t.Fatalf("cache poisoned to swallow invalid utf8: %v", out)
	}
}

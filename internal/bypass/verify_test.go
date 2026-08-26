package bypass_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wyw14/cry-148/internal/api"
	"github.com/wyw14/cry-148/internal/service"
)

func TestCanceledBypassRequestCannotCommitLater(t *testing.T) {
	runtime, err := service.NewRuntime(context.Background(), t.TempDir(), time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Close()
	if err := runtime.Bootstrap(time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(api.NewRouter(runtime, t.TempDir()))
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/api/operations/bypass", bytes.NewBufferString(`{"reason":"urgent refractory protection","operator":"shift-a","emergency":true}`))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	done := make(chan struct{})
	go func() {
		response, _ := server.Client().Do(request)
		if response != nil {
			response.Body.Close()
		}
		close(done)
	}()
	time.Sleep(5 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("canceled HTTP request did not return")
	}
	time.Sleep(60 * time.Millisecond)
	if runtime.Operations().Route().Bypass {
		t.Fatal("canceled request committed a bypass route")
	}
}

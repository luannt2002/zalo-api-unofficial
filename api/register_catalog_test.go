package api

import (
	"context"
	"testing"

	"github.com/luannt2002/zalo-api-unofficial/session"
)

func TestRegisterCatalogFactory(t *testing.T) {
	sc := session.NewContext()
	sc.SealLogin(session.Seal{
		UID:       "12345",
		UserAgent: "test",
		SecretKey: session.SecretKey("dGVzdC1zZWNyZXQta2V5LTE2Yg=="),
		Settings:  &session.Settings{},
	})

	fn, err := registerCatalogFactory(sc, &api{sc: sc})
	if err != nil {
		t.Fatalf("registerCatalogFactory failed: %v", err)
	}

	// Calling against unmocked/offline network is expected to fail with a network error,
	// verifying payload construction and encryption execute properly without panic.
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // canceled context should fail immediately
	_, err = fn(ctx, true)
	if err == nil {
		t.Fatal("expected error with canceled context")
	}
}

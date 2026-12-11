package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/luannt2002/zalo-api-unofficial/internal/cryptox"
	"github.com/luannt2002/zalo-api-unofficial/session"
)

func TestGetPhonebookV2RequestAndResponse(t *testing.T) {
	rawKey := []byte("0123456789abcdef0123456789abcdef")
	secretKey := session.SecretKey(base64.StdEncoding.EncodeToString(rawKey))

	var capturedSrc string
	var capturedVersion int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/api/social/friend/phonebook/v2" {
			t.Errorf("expected path /api/social/friend/phonebook/v2, got %s", r.URL.Path)
		}
		capturedSrc = r.URL.Query().Get("src")

		encParams := r.URL.Query().Get("params")
		plain, err := cryptox.DecodeAESCBC(rawKey, encParams)
		if err != nil {
			t.Fatalf("decode request params: %v", err)
		}
		var p map[string]any
		if err := json.Unmarshal(plain, &p); err != nil {
			t.Fatalf("unmarshal request params: %v", err)
		}
		capturedVersion = int64(p["phonebook_version"].(float64))

		inner := map[string]any{
			"error_code": 0,
			"data": map[string]any{
				"version": "1765400123",
				"phonebook": map[string]string{
					"uid_1": "Contact A",
					"uid_2": "Contact B",
				},
			},
		}
		innerBytes, _ := json.Marshal(inner)
		encResp, err := cryptox.EncodeAESCBC(rawKey, string(innerBytes), cryptox.EncryptTypeBase64)
		if err != nil {
			t.Fatalf("encode response: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error_code": 0,
			"data":       encResp,
		})
	}))
	defer srv.Close()

	sc := session.NewContext(session.WithHTTPClient(srv.Client()))
	sc.SealLogin(session.Seal{
		UID:       "999000111",
		IMEI:      "test-imei-pb",
		UserAgent: "test-ua",
		SecretKey: secretKey,
		LoginInfo: &session.LoginInfo{
			ZpwServiceMapV3: session.ZpwServiceMapV3{
				Profile: []string{srv.URL},
			},
		},
		Settings: &session.Settings{},
	})

	fn, err := getPhonebookV2Factory(sc, &api{sc: sc})
	if err != nil {
		t.Fatalf("factory failed: %v", err)
	}

	res, err := fn(context.Background(), GetPhonebookV2Options{
		PhonebookVersion: 0,
		Src:              2,
	})
	if err != nil {
		t.Fatalf("GetPhonebookV2 failed: %v", err)
	}
	if capturedVersion != 0 {
		t.Fatalf("expected phonebook_version=0, got %d", capturedVersion)
	}
	if capturedSrc != "2" {
		t.Fatalf("expected src=2, got %q", capturedSrc)
	}
	if res.Version != 1765400123 {
		t.Fatalf("expected version=1765400123, got %d", res.Version)
	}
	if len(res.Phonebook) != 2 || res.Phonebook["uid_1"] != "Contact A" {
		t.Fatalf("unexpected phonebook map: %+v", res.Phonebook)
	}
}

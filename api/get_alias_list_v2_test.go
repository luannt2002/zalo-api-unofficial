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

func TestGetAliasListV2RequestAndPagination(t *testing.T) {
	rawKey := []byte("0123456789abcdef0123456789abcdef") // 32 bytes AES-256 test key
	secretKey := session.SecretKey(base64.StdEncoding.EncodeToString(rawKey))

	var capturedPayloads []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		if r.URL.Path != "/api/alias/list/v2" {
			t.Errorf("expected path /api/alias/list/v2, got %s", r.URL.Path)
		}

		encParams := r.URL.Query().Get("params")
		plain, err := cryptox.DecodeAESCBC(rawKey, encParams)
		if err != nil {
			t.Fatalf("decode request params: %v", err)
		}
		var p map[string]any
		if err := json.Unmarshal(plain, &p); err != nil {
			t.Fatalf("unmarshal request params: %v", err)
		}
		capturedPayloads = append(capturedPayloads, p)

		page := int(p["page"].(float64))
		var inner map[string]any
		if page == 1 {
			inner = map[string]any{
				"error_code": 0,
				"data": map[string]any{
					"items": []map[string]string{
						{"userId": "u1", "alias": "Alias One"},
						{"userId": "u2", "alias": "Alias Two"},
					},
					"updateTime": "1765400000000",
					"hasMore":    true,
				},
			}
		} else {
			inner = map[string]any{
				"error_code": 0,
				"data": map[string]any{
					"items": []map[string]string{
						{"userId": "u3", "alias": "Alias Three"},
					},
					"updateTime": "1765400000000",
					"hasMore":    0, // numeric false encoding
				},
			}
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
		IMEI:      "test-imei-v2",
		UserAgent: "test-ua",
		SecretKey: secretKey,
		LoginInfo: &session.LoginInfo{
			ZpwServiceMapV3: session.ZpwServiceMapV3{
				Alias: []string{srv.URL},
			},
		},
		Settings: &session.Settings{},
	})

	fn, err := getAliasListV2Factory(sc, &api{sc: sc})
	if err != nil {
		t.Fatalf("factory failed: %v", err)
	}

	// Page 1 with zero options -> verify defaults (page=1, count=100, src=-1)
	res1, err := fn(context.Background(), GetAliasListV2Options{})
	if err != nil {
		t.Fatalf("page 1 failed: %v", err)
	}
	if len(res1.Items) != 2 || res1.Items[0].UserID != "u1" || res1.Items[0].Alias != "Alias One" {
		t.Fatalf("unexpected page 1 items: %+v", res1.Items)
	}
	if !res1.HasNextPage(100) {
		t.Fatalf("expected HasNextPage=true when hasMore=true")
	}
	if got := int(capturedPayloads[0]["count"].(float64)); got != 100 {
		t.Fatalf("expected default count=100, got %d", got)
	}
	if got := int(capturedPayloads[0]["src"].(float64)); got != int(AliasListV2SourceDefault) {
		t.Fatalf("expected default src=-1, got %d", got)
	}

	// Page 2 with explicit src=NO_DATA(1), count=200 -> numeric hasMore=0 -> HasNextPage=false
	res2, err := fn(context.Background(), GetAliasListV2Options{
		Page:  2,
		Count: 200,
		Src:   AliasListV2SourceNoData,
	})
	if err != nil {
		t.Fatalf("page 2 failed: %v", err)
	}
	if len(res2.Items) != 1 || res2.Items[0].UserID != "u3" {
		t.Fatalf("unexpected page 2 items: %+v", res2.Items)
	}
	if res2.HasNextPage(200) {
		t.Fatalf("expected HasNextPage=false when numeric hasMore=0")
	}
	if got := int(capturedPayloads[1]["src"].(float64)); got != int(AliasListV2SourceNoData) {
		t.Fatalf("expected src=1, got %d", got)
	}
}

func TestGetAliasListV2HasNextPageFallback(t *testing.T) {
	var r GetAliasListV2Response
	if err := json.Unmarshal([]byte(`{"items":[{"userId":"a","alias":"A"},{"userId":"b","alias":"B"}],"updateTime":"1"}`), &r); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if r.HasMore != nil {
		t.Fatalf("expected nil HasMore when omitted")
	}
	if !r.HasNextPage(2) {
		t.Fatalf("expected HasNextPage(2)=true when len(items)==2")
	}
	if r.HasNextPage(10) {
		t.Fatalf("expected HasNextPage(10)=false when len(items)<10")
	}
}

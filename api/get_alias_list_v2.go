package api

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/luannt2002/zalo-api-unofficial/errs"
	"github.com/luannt2002/zalo-api-unofficial/internal/httpx"
	"github.com/luannt2002/zalo-api-unofficial/internal/jsonx"
	"github.com/luannt2002/zalo-api-unofficial/session"
)

// AliasListV2Source identifies the trigger reason sent to /api/alias/list/v2 (cmd 12205),
// matching Zalo Web's official alias fetch source enum.
type AliasListV2Source int

const (
	AliasListV2SourceDefault            AliasListV2Source = -1 // Default fallback when unset
	AliasListV2SourceNoData             AliasListV2Source = 1  // NO_DATA
	AliasListV2SourceVersionChanged     AliasListV2Source = 2  // VERSION_CHANGED
	AliasListV2SourceWarningCtrlPolling AliasListV2Source = 3  // WARNING_CTRL_POLLING
	AliasListV2SourceUpdateSignal       AliasListV2Source = 4  // UPDATE_SIGNAL
	AliasListV2SourcePeriodicSync       AliasListV2Source = 5  // PERIODIC_SYNC
	AliasListV2SourceLastError          AliasListV2Source = 6  // LAST_ERROR
	AliasListV2SourceLogin              AliasListV2Source = 7  // LOGIN
)

type (
	GetAliasListV2Options struct {
		Page  int               // 1-based page number (default: 1)
		Count int               // Items per page (default: 100)
		Src   AliasListV2Source // Sync trigger source (default: AliasListV2SourceDefault = -1)
	}

	GetAliasListV2Response struct {
		Items      []GetAliasListItem `json:"items"`
		UpdateTime string             `json:"updateTime"`
		HasMore    *bool              `json:"hasMore,omitempty"`
	}

	GetAliasListV2Fn = func(ctx context.Context, options GetAliasListV2Options) (*GetAliasListV2Response, error)
)

// UnmarshalJSON decodes GetAliasListV2Response defensively, accepting both
// boolean (true/false) and numeric (1/0) encodings for hasMore.
func (r *GetAliasListV2Response) UnmarshalJSON(data []byte) error {
	var raw struct {
		Items      []GetAliasListItem `json:"items"`
		UpdateTime string             `json:"updateTime"`
		HasMore    json.RawMessage    `json:"hasMore"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	r.Items = raw.Items
	r.UpdateTime = raw.UpdateTime
	r.HasMore = nil

	if len(raw.HasMore) > 0 && string(raw.HasMore) != "null" {
		var b bool
		if err := json.Unmarshal(raw.HasMore, &b); err == nil {
			r.HasMore = &b
		} else {
			var n int
			if err := json.Unmarshal(raw.HasMore, &n); err == nil {
				v := n != 0
				r.HasMore = &v
			}
		}
	}
	return nil
}

// HasNextPage mirrors Zalo Web's pagination continuation rule for /api/alias/list/v2:
// if the server included hasMore, honor Boolean(hasMore); otherwise fall back to len(Items) == requestedCount.
func (r *GetAliasListV2Response) HasNextPage(requestedCount int) bool {
	if r == nil {
		return false
	}
	if r.HasMore != nil {
		return *r.HasMore
	}
	if requestedCount <= 0 {
		requestedCount = 100
	}
	return len(r.Items) == requestedCount
}

func (a *api) GetAliasListV2(ctx context.Context, options GetAliasListV2Options) (*GetAliasListV2Response, error) {
	return a.e.GetAliasListV2(ctx, options)
}

var getAliasListV2Factory = apiFactory[*GetAliasListV2Response, GetAliasListV2Fn]()(
	func(a *api, sc session.Context, u factoryUtils[*GetAliasListV2Response]) (GetAliasListV2Fn, error) {
		base := jsonx.FirstOr(sc.GetZpwService("alias"), "")
		serviceURL := u.MakeURL(base+"/api/alias/list/v2", nil, true)

		return func(ctx context.Context, options GetAliasListV2Options) (*GetAliasListV2Response, error) {
			if options.Count <= 0 {
				options.Count = 100
			}
			if options.Page <= 0 {
				options.Page = 1
			}
			if options.Src == 0 {
				options.Src = AliasListV2SourceDefault
			}

			payload := map[string]any{
				"page":  options.Page,
				"count": options.Count,
				"src":   int(options.Src),
				"imei":  sc.IMEI(),
			}

			enc, err := u.EncodeAES(jsonx.Stringify(payload))
			if err != nil {
				return nil, errs.WrapZCA("failed to encrypt params", "api.GetAliasListV2", err)
			}

			url := u.MakeURL(serviceURL, map[string]any{"params": enc}, true)
			resp, err := u.Request(ctx, url, &httpx.RequestOptions{Method: http.MethodGet})
			if err != nil {
				return nil, err
			}
			defer resp.Body.Close()

			return u.Resolve(resp, true)
		}, nil
	},
)

package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/luannt2002/zalo-api-unofficial/errs"
	"github.com/luannt2002/zalo-api-unofficial/internal/httpx"
	"github.com/luannt2002/zalo-api-unofficial/internal/jsonx"
	"github.com/luannt2002/zalo-api-unofficial/session"
)

type (
	GetPhonebookV2Options struct {
		PhonebookVersion int64 // Last known phonebook version (0 fetches full phonebook)
		Src              int   // Optional trigger source query parameter (>0 to include &src=)
	}

	GetPhonebookV2Response struct {
		Version   int64             `json:"version"`
		Phonebook map[string]string `json:"phonebook"`
	}

	GetPhonebookV2Fn = func(ctx context.Context, options GetPhonebookV2Options) (*GetPhonebookV2Response, error)
)

// UnmarshalJSON decodes GetPhonebookV2Response defensively, accepting version as
// either JSON number or numeric string.
func (r *GetPhonebookV2Response) UnmarshalJSON(data []byte) error {
	var raw struct {
		Version   json.RawMessage   `json:"version"`
		Phonebook map[string]string `json:"phonebook"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	r.Phonebook = raw.Phonebook
	r.Version = 0

	if len(raw.Version) > 0 && string(raw.Version) != "null" {
		var n int64
		if err := json.Unmarshal(raw.Version, &n); err == nil {
			r.Version = n
		} else {
			var s string
			if err := json.Unmarshal(raw.Version, &s); err == nil && s != "" {
				if parsed, pErr := strconv.ParseInt(s, 10, 64); pErr == nil {
					r.Version = parsed
				}
			}
		}
	}
	return nil
}

func (a *api) GetPhonebookV2(ctx context.Context, options GetPhonebookV2Options) (*GetPhonebookV2Response, error) {
	return a.e.GetPhonebookV2(ctx, options)
}

var getPhonebookV2Factory = apiFactory[*GetPhonebookV2Response, GetPhonebookV2Fn]()(
	func(a *api, sc session.Context, u factoryUtils[*GetPhonebookV2Response]) (GetPhonebookV2Fn, error) {
		base := jsonx.FirstOr(sc.GetZpwService("profile"), "")
		serviceURL := u.MakeURL(base+"/api/social/friend/phonebook/v2", nil, true)

		return func(ctx context.Context, options GetPhonebookV2Options) (*GetPhonebookV2Response, error) {
			if options.PhonebookVersion < 0 {
				options.PhonebookVersion = 0
			}

			payload := map[string]any{
				"phonebook_version": options.PhonebookVersion,
			}

			enc, err := u.EncodeAES(jsonx.Stringify(payload))
			if err != nil {
				return nil, errs.WrapZCA("failed to encrypt params", "api.GetPhonebookV2", err)
			}

			query := map[string]any{"params": enc}
			if options.Src > 0 {
				query["src"] = options.Src
			}

			url := u.MakeURL(serviceURL, query, true)
			resp, err := u.Request(ctx, url, &httpx.RequestOptions{Method: http.MethodGet})
			if err != nil {
				return nil, err
			}
			defer resp.Body.Close()

			return u.Resolve(resp, true)
		}, nil
	},
)

package api

import (
	"context"
	"net/http"

	"github.com/luannt2002/zalo-api-unofficial/errs"
	"github.com/luannt2002/zalo-api-unofficial/internal/httpx"
	"github.com/luannt2002/zalo-api-unofficial/internal/jsonx"
	"github.com/luannt2002/zalo-api-unofficial/session"
)

type (
	RegisterCatalogResponse = string
	RegisterCatalogFn       = func(ctx context.Context, enable bool) (RegisterCatalogResponse, error)
)

func (a *api) RegisterCatalog(ctx context.Context, enable bool) (RegisterCatalogResponse, error) {
	return a.e.RegisterCatalog(ctx, enable)
}

var registerCatalogFactory = apiFactory[RegisterCatalogResponse, RegisterCatalogFn]()(
	func(a *api, sc session.Context, u factoryUtils[RegisterCatalogResponse]) (RegisterCatalogFn, error) {
		base := jsonx.FirstOr(sc.GetZpwService("catalog"), "")
		serviceURL := u.MakeURL(base+"/api/prodcatalog/catalog/register", nil, true)

		return func(ctx context.Context, enable bool) (RegisterCatalogResponse, error) {
			payload := map[string]any{
				"enable": jsonx.B2I(enable),
			}

			enc, err := u.EncodeAES(jsonx.Stringify(payload))
			if err != nil {
				return "", errs.WrapZCA("failed to encrypt params", "api.RegisterCatalog", err)
			}

			body := httpx.BuildFormBody(map[string]string{"params": enc})
			resp, err := u.Request(ctx, serviceURL, &httpx.RequestOptions{
				Method: http.MethodPost,
				Body:   body,
			})
			if err != nil {
				return "", err
			}
			defer resp.Body.Close()

			return u.Resolve(resp, true)
		}, nil
	},
)

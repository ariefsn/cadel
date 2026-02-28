package clients

import (
	"openapi/surat"

	"github.com/ariefsn/cadel/pkg/env"
)

type Api struct {
	Surat *surat.APIClient
}

func ApiClient(env *env.Env) *Api {
	apiSurat := surat.NewAPIClient(&surat.Configuration{
		Servers: surat.ServerConfigurations{
			{
				URL: env.Urls.Surat,
			},
		},
	})

	return &Api{
		Surat: apiSurat,
	}
}

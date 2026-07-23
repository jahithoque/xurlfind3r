// Package fofa implements functions to search URLs from fofa.
package fofa

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/hueristiq/xurlfind3r/pkg/xurlfind3r/httpclient"
	"github.com/hueristiq/xurlfind3r/pkg/xurlfind3r/sources"
	"github.com/valyala/fasthttp"
)

type Source struct{}

// response is intentionally tolerant of unknown/missing fields: if FOFA's
// actual response shape differs from what's modeled here, Unmarshal still
// succeeds and Results ends up empty rather than erroring out.
type response struct {
	Error   bool       `json:"error"`
	Results [][]string `json:"results"`
}

func (source *Source) Run(config *sources.Configuration) (URLsChannel chan sources.URL) {
	URLsChannel = make(chan sources.URL)

	go func() {
		defer close(URLsChannel)

		if config.Keys.FofaEmail == "" || config.Keys.FofaKey == "" {
			return
		}

		query := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf(`domain="%s"`, config.Domain)))

		reqURL := fmt.Sprintf("https://fofa.info/api/v1/search/all?email=%s&key=%s&qbase64=%s&fields=host&size=10000", config.Keys.FofaEmail, config.Keys.FofaKey, query)

		var (
			err     error
			res     *fasthttp.Response
			results response
		)

		res, err = httpclient.SimpleGet(reqURL)
		if err != nil {
			return
		}

		err = json.Unmarshal(res.Body(), &results)

		fasthttp.ReleaseResponse(res)

		if err != nil || results.Error {
			return
		}

		for _, row := range results.Results {
			if len(row) == 0 {
				continue
			}

			URL := row[0]

			if !sources.IsValid(URL) {
				continue
			}

			if !sources.IsInScope(URL, config.Domain, config.IncludeSubdomains) {
				continue
			}

			URLsChannel <- sources.URL{Source: source.Name(), Value: URL}
		}
	}()

	return
}

func (source *Source) Name() string {
	return "fofa"
}

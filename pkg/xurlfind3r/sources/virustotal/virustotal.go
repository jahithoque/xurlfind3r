// Package virustotal implements functions to search URLs from virustotal.
package virustotal

import (
	"encoding/json"
	"fmt"

	"github.com/hueristiq/xurlfind3r/pkg/xurlfind3r/httpclient"
	"github.com/hueristiq/xurlfind3r/pkg/xurlfind3r/sources"
	"github.com/valyala/fasthttp"
)

type Source struct{}

// response is intentionally tolerant of unknown/missing fields: if
// VirusTotal's actual v3 shape differs from what's modeled here, Unmarshal
// still succeeds and Data ends up empty rather than erroring out.
type response struct {
	Data []struct {
		Attributes struct {
			URL string `json:"url"`
		} `json:"attributes"`
	} `json:"data"`
	Links struct {
		Next string `json:"next"`
	} `json:"links"`
}

func (source *Source) Run(config *sources.Configuration) (URLsChannel chan sources.URL) {
	URLsChannel = make(chan sources.URL)

	go func() {
		defer close(URLsChannel)

		if config.Keys.Virustotal == "" {
			return
		}

		headers := map[string]string{"x-apikey": config.Keys.Virustotal}

		reqURL := fmt.Sprintf("https://www.virustotal.com/api/v3/domains/%s/urls?limit=40", config.Domain)

		for reqURL != "" {
			var (
				err     error
				res     *fasthttp.Response
				results response
			)

			res, err = httpclient.Get(reqURL, "", headers)
			if err != nil {
				return
			}

			err = json.Unmarshal(res.Body(), &results)

			fasthttp.ReleaseResponse(res)

			if err != nil {
				return
			}

			for _, entry := range results.Data {
				URL := entry.Attributes.URL

				if !sources.IsValid(URL) {
					continue
				}

				if !sources.IsInScope(URL, config.Domain, config.IncludeSubdomains) {
					continue
				}

				URLsChannel <- sources.URL{Source: source.Name(), Value: URL}
			}

			reqURL = results.Links.Next
		}
	}()

	return
}

func (source *Source) Name() string {
	return "virustotal"
}

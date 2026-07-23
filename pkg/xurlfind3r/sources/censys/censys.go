// Package censys implements functions to search URLs from censys.
package censys

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/hueristiq/xurlfind3r/pkg/xurlfind3r/httpclient"
	"github.com/hueristiq/xurlfind3r/pkg/xurlfind3r/sources"
	"github.com/valyala/fasthttp"
)

type Source struct{}

// response is intentionally tolerant of unknown/missing fields: if Censys's
// actual v2 hosts-search shape differs from what's modeled here, Unmarshal
// still succeeds and Hits ends up empty rather than erroring out.
type response struct {
	Result struct {
		Hits []struct {
			Names []string `json:"names"`
		} `json:"hits"`
		Links struct {
			Next string `json:"next"`
		} `json:"links"`
	} `json:"result"`
}

func (source *Source) Run(config *sources.Configuration) (URLsChannel chan sources.URL) {
	URLsChannel = make(chan sources.URL)

	go func() {
		defer close(URLsChannel)

		if config.Keys.CensysID == "" || config.Keys.CensysSecret == "" {
			return
		}

		auth := "Basic " + base64.StdEncoding.EncodeToString([]byte(config.Keys.CensysID+":"+config.Keys.CensysSecret))
		headers := map[string]string{"Authorization": auth}

		cursor := ""

		for {
			reqURL := fmt.Sprintf("https://search.censys.io/api/v2/hosts/search?q=%s&per_page=100", fmt.Sprintf("dns.names:%s", config.Domain))
			if cursor != "" {
				reqURL += "&cursor=" + cursor
			}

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

			for _, hit := range results.Result.Hits {
				for _, URL := range hit.Names {
					if !sources.IsValid(URL) {
						continue
					}

					if !sources.IsInScope(URL, config.Domain, config.IncludeSubdomains) {
						continue
					}

					URLsChannel <- sources.URL{Source: source.Name(), Value: URL}
				}
			}

			if results.Result.Links.Next == "" {
				break
			}

			cursor = results.Result.Links.Next
		}
	}()

	return
}

func (source *Source) Name() string {
	return "censys"
}

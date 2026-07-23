// Package shodan implements functions to search URLs from shodan.
package shodan

import (
	"encoding/json"
	"fmt"

	"github.com/hueristiq/xurlfind3r/pkg/xurlfind3r/httpclient"
	"github.com/hueristiq/xurlfind3r/pkg/xurlfind3r/sources"
	"github.com/valyala/fasthttp"
)

type Source struct{}

type response struct {
	Subdomains []string `json:"subdomains"`
}

func (source *Source) Run(config *sources.Configuration) (URLsChannel chan sources.URL) {
	URLsChannel = make(chan sources.URL)

	go func() {
		defer close(URLsChannel)

		if config.Keys.Shodan == "" {
			return
		}

		var (
			err     error
			res     *fasthttp.Response
			results response
		)

		res, err = httpclient.SimpleGet(fmt.Sprintf("https://api.shodan.io/dns/domain/%s?key=%s", config.Domain, config.Keys.Shodan))
		if err != nil {
			return
		}

		defer fasthttp.ReleaseResponse(res)

		if err = json.Unmarshal(res.Body(), &results); err != nil {
			return
		}

		for _, subdomain := range results.Subdomains {
			if subdomain == "" {
				continue
			}

			URL := fmt.Sprintf("%s.%s", subdomain, config.Domain)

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
	return "shodan"
}

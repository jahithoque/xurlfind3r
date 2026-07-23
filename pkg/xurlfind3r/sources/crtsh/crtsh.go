// Package crtsh implements functions to search URLs from crt.sh.
package crtsh

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hueristiq/xurlfind3r/pkg/xurlfind3r/httpclient"
	"github.com/hueristiq/xurlfind3r/pkg/xurlfind3r/sources"
	"github.com/valyala/fasthttp"
)

type Source struct{}

type result struct {
	NameValue string `json:"name_value"`
}

func (source *Source) Run(config *sources.Configuration) (URLsChannel chan sources.URL) {
	URLsChannel = make(chan sources.URL)

	go func() {
		defer close(URLsChannel)

		var (
			err     error
			res     *fasthttp.Response
			results []result
		)

		res, err = httpclient.SimpleGet(fmt.Sprintf("https://crt.sh/?q=%%25.%s&output=json", config.Domain))
		if err != nil {
			return
		}

		defer fasthttp.ReleaseResponse(res)

		if err = json.Unmarshal(res.Body(), &results); err != nil {
			return
		}

		seen := make(map[string]struct{})

		for _, entry := range results {
			for _, name := range strings.Split(entry.NameValue, "\n") {
				name = strings.TrimPrefix(strings.TrimSpace(name), "*.")
				if name == "" {
					continue
				}

				if _, ok := seen[name]; ok {
					continue
				}

				seen[name] = struct{}{}

				if !sources.IsValid(name) {
					continue
				}

				if !sources.IsInScope(name, config.Domain, config.IncludeSubdomains) {
					continue
				}

				URLsChannel <- sources.URL{Source: source.Name(), Value: name}
			}
		}
	}()

	return
}

func (source *Source) Name() string {
	return "crtsh"
}

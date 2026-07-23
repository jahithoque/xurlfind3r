package sources

import (
	"regexp"
)

// KeyGatedSources lists the sources that require credentials to return any
// results. Used both to mark them with `*` in `--list-sources` and to warn
// when a selected source has no credentials configured.
var KeyGatedSources = []string{"censys", "fofa", "github", "intelx", "shodan", "virustotal"}

type Keys struct {
	GitHub       []string `json:"github"`
	IntelXHost   string   `json:"intelXHost"`
	IntelXKey    string   `json:"intelXKey"`
	CensysID     string   `json:"censysID"`
	CensysSecret string   `json:"censysSecret"`
	FofaEmail    string   `json:"fofaEmail"`
	FofaKey      string   `json:"fofaKey"`
	Shodan       string   `json:"shodan"`
	Virustotal   string   `json:"virustotal"`
}

// Missing returns the names of the key-gated sources in KeyGatedSources that
// currently have no usable credentials configured.
func (keys Keys) Missing() (names []string) {
	unconfigured := map[string]bool{
		"github":     len(keys.GitHub) == 0,
		"intelx":     keys.IntelXHost == "" || keys.IntelXKey == "",
		"censys":     keys.CensysID == "" || keys.CensysSecret == "",
		"fofa":       keys.FofaEmail == "" || keys.FofaKey == "",
		"shodan":     keys.Shodan == "",
		"virustotal": keys.Virustotal == "",
	}

	for _, name := range KeyGatedSources {
		if unconfigured[name] {
			names = append(names, name)
		}
	}

	return
}

type Configuration struct {
	Keys               Keys
	Domain             string
	IncludeSubdomains  bool
	ParseWaybackRobots bool
	ParseWaybackSource bool
	URLsRegex          *regexp.Regexp
	MediaURLsRegex     *regexp.Regexp
	RobotsURLsRegex    *regexp.Regexp
}

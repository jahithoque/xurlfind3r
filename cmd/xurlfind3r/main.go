package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	hqlog "github.com/hueristiq/hqgoutils/log"
	"github.com/hueristiq/hqgoutils/log/formatter"
	"github.com/hueristiq/hqgoutils/log/levels"
	"github.com/hueristiq/xurlfind3r/internal/configuration"
	"github.com/hueristiq/xurlfind3r/pkg/xurlfind3r"
	"github.com/hueristiq/xurlfind3r/pkg/xurlfind3r/httpclient"
	"github.com/hueristiq/xurlfind3r/pkg/xurlfind3r/sources"
	"github.com/imdario/mergo"
	"github.com/logrusorgru/aurora/v3"
	"github.com/spf13/pflag"
)

var (
	au aurora.Aurora

	domain            string
	domainsList       string
	includeSubdomains bool
	listSources       bool
	sourcesToUse      []string
	skipWaybackRobots bool
	skipWaybackSource bool
	monochrome        bool
	output            string
	verbosity         string
	jsonOutput        bool
	matchRegexFlag    string
	filterRegexFlag   string
	extensionsFlag    string
	excludeExtsFlag   string
	proxy             string
	rateLimit         int
	timeout           int
)

func init() {
	// Handle command line arguments & flags
	pflag.StringVarP(&domain, "domain", "d", "", "")
	pflag.StringVarP(&domainsList, "list", "l", "", "")
	pflag.BoolVar(&includeSubdomains, "include-subdomains", false, "")
	pflag.BoolVar(&listSources, "list-sources", false, "")
	pflag.StringSliceVarP(&sourcesToUse, "sources", "s", sources.List, "")
	pflag.BoolVar(&skipWaybackRobots, "skip-wayback-robots", false, "")
	pflag.BoolVar(&skipWaybackSource, "skip-wayback-source", false, "")
	pflag.StringVar(&matchRegexFlag, "match-regex", "", "")
	pflag.StringVar(&filterRegexFlag, "filter-regex", "", "")
	pflag.StringVar(&extensionsFlag, "extensions", "", "")
	pflag.StringVar(&excludeExtsFlag, "exclude-extensions", "", "")
	pflag.StringVar(&proxy, "proxy", "", "")
	pflag.IntVar(&rateLimit, "rate-limit", 0, "")
	pflag.IntVar(&timeout, "timeout", 0, "")
	pflag.BoolVarP(&monochrome, "monochrome", "m", false, "")
	pflag.BoolVar(&jsonOutput, "json", false, "")
	pflag.StringVarP(&output, "output", "o", "", "")
	pflag.StringVarP(&verbosity, "verbosity", "v", string(levels.LevelInfo), "")

	pflag.CommandLine.SortFlags = false
	pflag.Usage = func() {
		fmt.Fprintln(os.Stderr, configuration.BANNER)

		h := "USAGE:\n"
		h += "  xurlfind3r [OPTIONS]\n"
		h += "  xurlfind3r config <show|add|remove> ...\n"

		h += "\nTARGET:\n"
		h += "  -d, --domain string              target domain\n"
		h += "  -l, --list string                file of domains, or read from stdin if piped\n"
		h += "      --include-subdomains bool    include domain's subdomains\n"

		h += "\nSOURCES:\n"
		h += "      --list-sources bool          list available sources\n"
		h += " -s   --sources strings            comma(,) separated sources to use (default: all)\n"

		h += "\nCONFIGURATION:\n"
		h += "      --skip-wayback-robots bool   skip parsing wayback robots.txt snapshots\n"
		h += "      --skip-wayback-source bool   skip parsing wayback source code snapshots\n"
		h += "      --proxy string               proxy URL (e.g. http://127.0.0.1:8080)\n"
		h += "      --rate-limit int             max requests per minute across all sources (default: unlimited)\n"
		h += "      --timeout int                max seconds to wait for results (default: unlimited, best-effort)\n"

		h += "\nFILTER:\n"
		h += "      --match-regex string         only output URLs matching this regex\n"
		h += "      --filter-regex string        exclude URLs matching this regex\n"
		h += "      --extensions string          comma(,) separated extensions to include (e.g. js,php)\n"
		h += "      --exclude-extensions string  comma(,) separated extensions to exclude\n"

		h += "\nOUTPUT:\n"
		h += "  -m, --monochrome                 no colored output mode\n"
		h += "      --json bool                  output each URL as a JSON line\n"
		h += "  -o, --output string              output file to write found URLs\n"
		h += fmt.Sprintf("  -v, --verbosity                  debug, info, warning, error, fatal or silent (default: %s)\n\n", string(levels.LevelInfo))

		fmt.Fprintln(os.Stderr, h)
	}

	pflag.Parse()

	// Initialize logger
	hqlog.DefaultLogger.SetMaxLevel(levels.LevelStr(verbosity))
	hqlog.DefaultLogger.SetFormatter(formatter.NewCLI(&formatter.CLIOptions{
		Colorize: !monochrome,
	}))

	// Handle configuration on initial run
	var (
		err    error
		config configuration.Configuration
	)

	_, err = os.Stat(configuration.ConfigurationFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			config = configuration.Default

			if err = configuration.Write(&config); err != nil {
				hqlog.Fatal().Msg(err.Error())
			}
		} else {
			hqlog.Fatal().Msg(err.Error())
		}
	} else {
		config, err = configuration.Read()
		if err != nil {
			hqlog.Fatal().Msg(err.Error())
		}

		if config.Version != configuration.VERSION {
			if err = mergo.Merge(&config, configuration.Default); err != nil {
				hqlog.Fatal().Msg(err.Error())
			}

			config.Version = configuration.VERSION

			if err = configuration.Write(&config); err != nil {
				hqlog.Fatal().Msg(err.Error())
			}
		}
	}

	au = aurora.NewAurora(!monochrome)

	if proxy != "" {
		httpclient.SetProxy(proxy)
	}

	if rateLimit > 0 {
		httpclient.SetRateLimit(rateLimit)
	}
}

func main() {
	if pflag.Arg(0) == "config" {
		runConfigCommand(pflag.Args()[1:])

		return
	}

	if verbosity != string(levels.LevelSilent) {
		fmt.Fprintln(os.Stderr, configuration.BANNER)
	}

	config, err := configuration.Read()
	if err != nil {
		hqlog.Fatal().Msg(err.Error())
	}

	keys := config.GetKeys()

	// Handle sources listing
	if listSources {
		hqlog.Info().Msgf("current list of the available %v sources", au.Underline(strconv.Itoa(len(config.Sources))).Bold())
		hqlog.Info().Msg("sources marked with an * needs key or token")
		hqlog.Print().Msg("")

		keyGated := make(map[string]struct{}, len(sources.KeyGatedSources))

		for _, name := range sources.KeyGatedSources {
			keyGated[name] = struct{}{}
		}

		for _, source := range config.Sources {
			if _, ok := keyGated[source]; ok {
				hqlog.Print().Msgf("> %s *", source)
			} else {
				hqlog.Print().Msgf("> %s", source)
			}
		}

		hqlog.Print().Msg("")
		os.Exit(0)
	}

	domains, err := resolveDomains()
	if err != nil {
		hqlog.Fatal().Msg(err.Error())
	}

	if len(domains) == 0 {
		hqlog.Fatal().Msg("no domain(s) provided: use -d, -l, or pipe domains via stdin")
	}

	if missing := intersect(keys.Missing(), sourcesToUse); len(missing) > 0 && verbosity != string(levels.LevelSilent) {
		hqlog.Warn().Msgf("no credentials configured for: %s — these will return no results", strings.Join(missing, ", "))
	}

	matchRegex, filterRegex, err := compileFilterRegexes()
	if err != nil {
		hqlog.Fatal().Msg(err.Error())
	}

	extensions := toExtensionSet(extensionsFlag)
	excludeExtensions := toExtensionSet(excludeExtsFlag)

	var writer *bufio.Writer

	if output != "" {
		directory := filepath.Dir(output)

		if _, err = os.Stat(directory); os.IsNotExist(err) {
			if err = os.MkdirAll(directory, os.ModePerm); err != nil {
				hqlog.Fatal().Msg(err.Error())
			}
		}

		var file *os.File

		file, err = os.OpenFile(output, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			hqlog.Fatal().Msg(err.Error())
		}

		defer file.Close()

		writer = bufio.NewWriter(file)
		defer writer.Flush()
	}

	multiDomain := len(domains) > 1

	for _, currentDomain := range domains {
		runForDomain(currentDomain, multiDomain, keys, matchRegex, filterRegex, extensions, excludeExtensions, writer)
	}
}

func runForDomain(currentDomain string, multiDomain bool, keys sources.Keys, matchRegex, filterRegex *regexp.Regexp, extensions, excludeExtensions map[string]struct{}, writer *bufio.Writer) {
	if verbosity != string(levels.LevelSilent) {
		hqlog.Info().Msgf("finding URLs for %v.", au.Underline(currentDomain).Bold())

		if includeSubdomains {
			hqlog.Info().Msg("`--include-subdomains` used: includes subdomains' URLs.")
		}

		hqlog.Print().Msg("")
	}

	options := &xurlfind3r.Options{
		Domain:             currentDomain,
		IncludeSubdomains:  includeSubdomains,
		Sources:            sourcesToUse,
		Keys:               keys,
		ParseWaybackRobots: !skipWaybackRobots,
		ParseWaybackSource: !skipWaybackSource,
	}

	finder := xurlfind3r.New(options)
	URLs := finder.Find()

	var timeoutCh <-chan time.Time

	if timeout > 0 {
		timeoutCh = time.After(time.Duration(timeout) * time.Second)
	}

	for {
		select {
		case URL, ok := <-URLs:
			if !ok {
				return
			}

			if !passesFilters(URL.Value, matchRegex, filterRegex, extensions, excludeExtensions) {
				continue
			}

			printConsoleLine(currentDomain, URL, multiDomain)

			if writer != nil {
				fmt.Fprintln(writer, fileLine(currentDomain, URL, multiDomain))
			}
		case <-timeoutCh:
			if verbosity != string(levels.LevelSilent) {
				hqlog.Warn().Msgf("timeout reached for %s, moving on (in-flight requests may finish in the background)", currentDomain)
			}

			return
		}
	}
}

func resolveDomains() (domains []string, err error) {
	if domain != "" {
		domains = append(domains, domain)
	}

	if domainsList != "" {
		var file *os.File

		file, err = os.Open(domainsList)
		if err != nil {
			return
		}

		scanner := bufio.NewScanner(file)

		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}

			domains = append(domains, line)
		}

		err = scanner.Err()

		file.Close()

		if err != nil {
			return
		}
	}

	if len(domains) == 0 {
		stat, statErr := os.Stdin.Stat()
		if statErr == nil && (stat.Mode()&os.ModeCharDevice) == 0 {
			scanner := bufio.NewScanner(os.Stdin)

			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if line == "" {
					continue
				}

				domains = append(domains, line)
			}

			err = scanner.Err()
		}
	}

	return
}

func intersect(a, b []string) (result []string) {
	set := make(map[string]struct{}, len(b))

	for _, item := range b {
		set[item] = struct{}{}
	}

	for _, item := range a {
		if _, ok := set[item]; ok {
			result = append(result, item)
		}
	}

	return
}

func compileFilterRegexes() (matchRegex, filterRegex *regexp.Regexp, err error) {
	if matchRegexFlag != "" {
		matchRegex, err = regexp.Compile(matchRegexFlag)
		if err != nil {
			return
		}
	}

	if filterRegexFlag != "" {
		filterRegex, err = regexp.Compile(filterRegexFlag)
	}

	return
}

func toExtensionSet(flag string) map[string]struct{} {
	if flag == "" {
		return nil
	}

	set := make(map[string]struct{})

	for _, ext := range strings.Split(flag, ",") {
		ext = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(ext, ".")))
		if ext == "" {
			continue
		}

		set[ext] = struct{}{}
	}

	return set
}

func urlExtension(rawURL string) string {
	path := strings.SplitN(rawURL, "?", 2)[0]
	path = strings.SplitN(path, "#", 2)[0]

	return strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
}

func passesFilters(rawURL string, matchRegex, filterRegex *regexp.Regexp, extensions, excludeExtensions map[string]struct{}) bool {
	if matchRegex != nil && !matchRegex.MatchString(rawURL) {
		return false
	}

	if filterRegex != nil && filterRegex.MatchString(rawURL) {
		return false
	}

	if extensions != nil || excludeExtensions != nil {
		ext := urlExtension(rawURL)

		if extensions != nil {
			if _, ok := extensions[ext]; !ok {
				return false
			}
		}

		if excludeExtensions != nil {
			if _, ok := excludeExtensions[ext]; ok {
				return false
			}
		}
	}

	return true
}

type jsonLine struct {
	Domain string `json:"domain,omitempty"`
	Source string `json:"source"`
	URL    string `json:"url"`
}

func printConsoleLine(currentDomain string, URL sources.URL, multiDomain bool) {
	if jsonOutput {
		hqlog.Print().Msg(marshalJSONLine(currentDomain, URL, multiDomain))

		return
	}

	if verbosity == string(levels.LevelSilent) {
		hqlog.Print().Msg(URL.Value)

		return
	}

	if multiDomain {
		hqlog.Print().Msgf("[%s] [%s] %s", currentDomain, au.BrightBlue(URL.Source), URL.Value)
	} else {
		hqlog.Print().Msgf("[%s] %s", au.BrightBlue(URL.Source), URL.Value)
	}
}

func fileLine(currentDomain string, URL sources.URL, multiDomain bool) string {
	if jsonOutput {
		return marshalJSONLine(currentDomain, URL, multiDomain)
	}

	if multiDomain {
		return fmt.Sprintf("[%s] %s", currentDomain, URL.Value)
	}

	return URL.Value
}

func marshalJSONLine(currentDomain string, URL sources.URL, multiDomain bool) string {
	line := jsonLine{Source: URL.Source, URL: URL.Value}

	if multiDomain {
		line.Domain = currentDomain
	}

	encoded, err := json.Marshal(line)
	if err != nil {
		return URL.Value
	}

	return string(encoded)
}

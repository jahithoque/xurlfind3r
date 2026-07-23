package main

import (
	"fmt"
	"os"
	"strings"

	hqlog "github.com/hueristiq/hqgoutils/log"
	"github.com/hueristiq/xurlfind3r/internal/configuration"
	"gopkg.in/yaml.v3"
)

var configurableSources = []string{"censys", "fofa", "github", "intelx", "shodan", "virustotal"}

// runConfigCommand handles `xurlfind3r config <show|add|remove> ...` and
// always exits the process; it is only reached when the first non-flag
// argument to the CLI is "config".
func runConfigCommand(args []string) {
	if len(args) == 0 {
		printConfigUsage()
		os.Exit(1)
	}

	switch args[0] {
	case "show":
		configShow()
	case "add":
		if len(args) != 3 {
			printConfigUsage()
			os.Exit(1)
		}

		configMutate(args[1], args[2], true)
	case "remove":
		if len(args) != 3 {
			printConfigUsage()
			os.Exit(1)
		}

		configMutate(args[1], args[2], false)
	default:
		printConfigUsage()
		os.Exit(1)
	}

	os.Exit(0)
}

func printConfigUsage() {
	fmt.Fprintln(os.Stderr, "USAGE:")
	fmt.Fprintln(os.Stderr, "  xurlfind3r config show")
	fmt.Fprintf(os.Stderr, "  xurlfind3r config add <source> <value>      sources: %s\n", strings.Join(configurableSources, ", "))
	fmt.Fprintf(os.Stderr, "  xurlfind3r config remove <source> <value>   sources: %s\n", strings.Join(configurableSources, ", "))
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "  censys values are pairs formatted `id:secret`; fofa values are `email:key`")
}

func configShow() {
	config, err := configuration.Read()
	if err != nil {
		hqlog.Fatal().Msg(err.Error())
	}

	fmt.Println(configuration.ConfigurationFilePath)
	fmt.Println()

	enc := yaml.NewEncoder(os.Stdout)
	enc.SetIndent(4)

	if err = enc.Encode(&config); err != nil {
		hqlog.Fatal().Msg(err.Error())
	}
}

func configMutate(source, value string, add bool) {
	if !isKnownConfigurableSource(source) {
		hqlog.Fatal().Msgf("unknown source %q, expected one of: %s", source, strings.Join(configurableSources, ", "))
	}

	config, err := configuration.Read()
	if err != nil {
		hqlog.Fatal().Msg(err.Error())
	}

	field := configKeysField(&config.Keys, source)

	if add {
		*field = append(*field, value)
	} else {
		filtered := (*field)[:0]

		for _, existing := range *field {
			if existing != value {
				filtered = append(filtered, existing)
			}
		}

		*field = filtered
	}

	if err = configuration.Write(&config); err != nil {
		hqlog.Fatal().Msg(err.Error())
	}

	if add {
		hqlog.Info().Msgf("added key for %s", source)
	} else {
		hqlog.Info().Msgf("removed key for %s", source)
	}
}

func isKnownConfigurableSource(source string) bool {
	for _, known := range configurableSources {
		if known == source {
			return true
		}
	}

	return false
}

func configKeysField(keys *configuration.Keys, source string) *[]string {
	switch source {
	case "censys":
		return &keys.Censys
	case "fofa":
		return &keys.Fofa
	case "github":
		return &keys.Github
	case "intelx":
		return &keys.Intelx
	case "shodan":
		return &keys.Shodan
	case "virustotal":
		return &keys.Virustotal
	}

	return nil
}

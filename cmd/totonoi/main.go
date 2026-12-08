package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/kelseyhightower/envconfig"

	totonoi "github.com/komapotter/totonoi"
	"github.com/komapotter/totonoi/internal/auth"
)

type Config struct {
	OpenAIKey string `envconfig:"OPENAI_API_KEY"`

	OpenAIModel           string  `envconfig:"OPENAI_MODEL" default:"gpt-6-luna"`
	OpenAITemperature     float64 `envconfig:"OPENAI_TEMPERATURE" default:"0.1"`
	OpenAIMaxTokens       int     `envconfig:"OPENAI_MAX_TOKENS" default:"2048"`
	OpenAIReasoningEffort string  `envconfig:"OPENAI_REASONING_EFFORT" default:"low"`
}

type options struct {
	format    string
	model     string
	clipboard bool
	verbose   bool
}

// credentialStore is the secret backend used when polishing.
// Tests replace it with an in-memory store; production uses the OS keyring.
var credentialStore auth.Store = auth.KeyringStore{}

// openAIURL is the Chat Completions endpoint. Tests replace it with httptest.
var openAIURL = totonoi.DefaultOpenAIURL

// copyToClipboard copies to pbcopy. Tests replace it.
var copyToClipboard totonoi.ClipboardFunc = totonoi.CopyToClipboardPBCopy

func registerAppFlags(fs *flag.FlagSet, opt *options) {
	fs.StringVar(&opt.format, "format", string(totonoi.FormatPlain), "Output format: plain (default) or structured")
	fs.StringVar(&opt.model, "model", "", "OpenAI model (overrides OPENAI_MODEL)")
	fs.BoolVar(&opt.clipboard, "clipboard", false, "Also copy the result to the clipboard via pbcopy")
	fs.BoolVar(&opt.clipboard, "c", false, "Shortcut for --clipboard")
	fs.BoolVar(&opt.verbose, "v", false, "Log the raw OpenAI response to stderr")
}

func printHelp(w io.Writer) {
	fmt.Fprint(w, `Usage: totonoi [options] [text...]
       totonoi version
       totonoi auth <command>

Clean fillers and restatements from speech-to-text and format the result
as a prompt. Arguments are used as input; otherwise stdin is read.
Empty input is an error. Only the polished text is written to stdout.

Options:
  --format plain|structured   Output shape (default: plain)
  --model NAME                OpenAI model (default: gpt-6-luna / OPENAI_MODEL)
  -c, --clipboard             Also copy the result via pbcopy
  -v                          Log the raw OpenAI response to stderr
  -h                          Show this help message

Commands:
  totonoi version
  totonoi auth register   Store an OpenAI API key in the OS keyring
  totonoi auth remove     Remove the stored OpenAI API key from the OS keyring
  totonoi auth status     Show whether an OpenAI API key is registered

API key resolution order:
  1. Environment variable OPENAI_API_KEY
  2. OS keyring
  3. Error suggesting: totonoi auth register

Environment Variables:
  OPENAI_API_KEY            Required unless registered via totonoi auth register
  OPENAI_MODEL              OpenAI model (default: gpt-6-luna)
  OPENAI_TEMPERATURE        Sampling temperature (default: 0.1; omitted when reasoning_effort is not none)
  OPENAI_MAX_TOKENS         Maximum completion tokens, including reasoning tokens (default: 2048)
  OPENAI_REASONING_EFFORT   Reasoning effort for gpt-6/gpt-5/o-series (default: low; none/low/medium/high/xhigh/max)
`)
}

func isAuthCommand(args []string) bool {
	return len(args) > 0 && args[0] == "auth"
}

func isVersionCommand(args []string) bool {
	return len(args) > 0 && args[0] == "version"
}

func validateOpenAIConfig(cfg *Config) error {
	effort, err := totonoi.NormalizeOpenAIReasoningEffort(cfg.OpenAIReasoningEffort)
	if err != nil {
		return err
	}
	cfg.OpenAIReasoningEffort = effort
	return nil
}

func loadAppConfig() (Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return cfg, fmt.Errorf("reading envvars: %w", err)
	}
	if err := validateOpenAIConfig(&cfg); err != nil {
		return cfg, err
	}

	creds, err := auth.Resolve(os.LookupEnv, credentialStore)
	if err != nil {
		return cfg, err
	}
	cfg.OpenAIKey = creds.OpenAIKey
	if err := creds.Validate(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func stdinIsTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	return isCharDevice(f)
}

func stderrIsTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	return isCharDevice(f)
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if isAuthCommand(args) {
		cli := &authCLI{
			store:  credentialStore,
			getenv: os.LookupEnv,
			stdin:  stdin,
			stdout: stdout,
			stderr: stderr,
		}
		return cli.run(args[1:])
	}
	if isVersionCommand(args) {
		fmt.Fprintln(stdout, versionString())
		return nil
	}

	var opt options
	fs := flag.NewFlagSet("totonoi", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { printHelp(fs.Output()) }
	registerAppFlags(fs, &opt)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	format, err := totonoi.ParseFormat(opt.format)
	if err != nil {
		return err
	}

	in, err := totonoi.ReadInput(fs.Args(), stdin, stdinIsTerminal(stdin))
	if err != nil {
		return err
	}

	cfg, err := loadAppConfig()
	if err != nil {
		return err
	}
	if strings.TrimSpace(opt.model) != "" {
		cfg.OpenAIModel = opt.model
	}

	complete := totonoi.OpenAICompleter(openAIURL, cfg.OpenAIKey, cfg.OpenAIModel, cfg.OpenAIReasoningEffort, cfg.OpenAITemperature, cfg.OpenAIMaxTokens, opt.verbose)

	sp := newSpinner(stderr, stderrIsTTY(stderr))
	sp.start()
	out, err := totonoi.Polish(complete, in, format)
	sp.stop()
	if err != nil {
		return err
	}

	var clip totonoi.ClipboardFunc
	if opt.clipboard {
		clip = copyToClipboard
	}
	return totonoi.WriteOutput(stdout, out, clip)
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		if !errors.Is(err, errAuthUsage) {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
		os.Exit(1)
	}
}

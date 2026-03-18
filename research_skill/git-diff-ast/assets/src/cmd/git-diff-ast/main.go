package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/anthropic/git-diff-ast/internal/diff"
	"github.com/anthropic/git-diff-ast/internal/output"
	"github.com/anthropic/git-diff-ast/internal/parser"
)

func main() {
	app := &cli.App{
		Name:    "git-diff-ast",
		Usage:   "Show which functions/classes/methods changed in a git diff",
		Version: "1.0.0",
		Commands: []*cli.Command{
			analyzeCmd(),
			commitCmd(),
			stagedCmd(),
		},
	}
	if err := app.Run(os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// ── Shared flags ──────────────────────────────────────────────────────────

func outputFlags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:    "format",
			Aliases: []string{"f"},
			Value:   "markdown",
			Usage:   "Output format: json | markdown | table | summary",
		},
		&cli.StringFlag{
			Name:  "filter",
			Usage: "Comma-separated unit types to include (function,class,method,import,type_alias)",
		},
		&cli.BoolFlag{
			Name:  "no-whitespace",
			Usage: "Exclude units where only whitespace changed",
		},
		&cli.BoolFlag{
			Name:  "no-generated",
			Usage: "Skip auto-generated files (*.pb.go, *.min.js, …)",
		},
		&cli.StringFlag{
			Name:    "out",
			Aliases: []string{"o"},
			Usage:   "Write output to file instead of stdout",
		},
	}
}

// ── Commands ──────────────────────────────────────────────────────────────

// analyze: read diff from stdin or a file
func analyzeCmd() *cli.Command {
	flags := append(outputFlags(),
		&cli.StringFlag{
			Name:    "file",
			Aliases: []string{"F"},
			Usage:   "Diff file path (default: read from stdin)",
		},
	)
	return &cli.Command{
		Name:  "analyze",
		Usage: "Analyze a diff file or stdin",
		Flags: flags,
		Action: func(c *cli.Context) error {
			var r io.Reader
			if p := c.String("file"); p != "" {
				f, err := os.Open(p)
				if err != nil {
					return err
				}
				defer f.Close()
				r = f
			} else {
				r = os.Stdin
			}
			data, err := io.ReadAll(r)
			if err != nil {
				return err
			}
			return run(string(data), c)
		},
	}
}

// commit <sha> [<sha_b>]: diff a single commit or range
func commitCmd() *cli.Command {
	return &cli.Command{
		Name:      "commit",
		Usage:     "Analyze changed units in a commit or commit range",
		ArgsUsage: "<sha> [<sha_b>]",
		Flags:     outputFlags(),
		Action: func(c *cli.Context) error {
			if c.NArg() < 1 {
				return fmt.Errorf("usage: git-diff-ast commit <sha> [<sha_b>]")
			}
			var gitArgs []string
			if c.NArg() == 1 {
				// git show is cleaner than git diff SHA^ SHA — no shell ^ expansion issues
				sha := c.Args().Get(0)
				gitArgs = []string{"show", "--unified=0", "--diff-filter=ACMRT", sha}
			} else {
				gitArgs = []string{"diff", "--unified=0", "--diff-filter=ACMRT",
					c.Args().Get(0), c.Args().Get(1)}
			}
			diffText, err := gitRun(gitArgs...)
			if err != nil {
				return err
			}
			return run(diffText, c)
		},
	}
}

// staged: diff staged (index vs HEAD)
func stagedCmd() *cli.Command {
	return &cli.Command{
		Name:  "staged",
		Usage: "Analyze changed units in staged changes",
		Flags: outputFlags(),
		Action: func(c *cli.Context) error {
			diffText, err := gitRun("diff", "--cached", "--unified=0", "--diff-filter=ACMRT")
			if err != nil {
				return err
			}
			return run(diffText, c)
		},
	}
}

// ── Core logic ────────────────────────────────────────────────────────────

func run(diffText string, c *cli.Context) error {
	if strings.TrimSpace(diffText) == "" {
		fmt.Fprintln(os.Stderr, "No diff content.")
		return nil
	}

	// Parse options
	opts := parser.AnalyzeOptions{
		SkipGenerated:  c.Bool("no-generated"),
		SkipWhitespace: c.Bool("no-whitespace"),
	}
	if filter := c.String("filter"); filter != "" {
		opts.FilterUnitTypes = make(map[parser.UnitType]struct{})
		for _, t := range strings.Split(filter, ",") {
			opts.FilterUnitTypes[parser.UnitType(strings.TrimSpace(t))] = struct{}{}
		}
	}

	// Analyze
	files := diff.SplitByFile(diffText)
	analyzer := parser.NewAnalyzer()
	units := analyzer.Analyze(files, opts)

	// Render
	outFmt := output.Format(c.String("format"))
	rendered, err := output.Render(units, outFmt)
	if err != nil {
		return err
	}

	// Write
	if outPath := c.String("out"); outPath != "" {
		return os.WriteFile(outPath, []byte(rendered+"\n"), 0644)
	}
	_, err = os.Stdout.WriteString(rendered + "\n")
	return err
}

func gitRun(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("git %s: %s", strings.Join(args[:1], ""), exitErr.Stderr)
		}
		return "", err
	}
	return string(out), nil
}

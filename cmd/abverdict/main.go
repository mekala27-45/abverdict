// Command abverdict explains one A/B test readout in plain language with
// the statistical guards a ship decision needs: significance under a
// sequential boundary, practical effect size, power and sample size,
// segment and Simpson checks, multiple metric correction, and a sample
// ratio mismatch check.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/mekala27-45/abverdict/internal/analyze"
	"github.com/mekala27-45/abverdict/internal/eval"
	"github.com/mekala27-45/abverdict/internal/experiment"
	"github.com/mekala27-45/abverdict/internal/report"
	"github.com/mekala27-45/abverdict/internal/stats"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	code := 0
	switch os.Args[1] {
	case "demo":
		err = runDemo()
	case "eval":
		code, err = runEval()
	case "analyze":
		code, err = runAnalyze(os.Args[2:])
	case "plan":
		err = runPlan(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		if code == 0 {
			code = 2
		}
	}
	os.Exit(code)
}

func usage() {
	fmt.Print(`abverdict: A/B test results explainer

Usage:
  abverdict demo
  abverdict eval
  abverdict analyze --in readout.json [--out dir] [--format text|markdown|html|json]
  abverdict plan --baseline 0.10 --lift 0.05 [--alpha 0.05] [--power 0.80]
  abverdict plan --mean 2.40 --sd 1.20 --lift 0.02 [--alpha 0.05] [--power 0.80]

Exit codes: 0 verdict reached or gates pass, 1 eval gate failure,
2 refused input or usage error, 3 inconclusive verdict on analyze.
`)
}

func printResult(r *analyze.Result) {
	fmt.Printf("%s: %s\n", r.Name, strings.ToUpper(string(r.Verdict)))
	for _, line := range r.Plain {
		fmt.Println(" ", line)
	}
}

func runDemo() error {
	for _, in := range []*experiment.Input{
		analyze.SampleShip(), analyze.SamplePeek(), analyze.SampleContinuous(),
	} {
		printResult(analyze.Analyze(in))
		fmt.Println()
	}
	return nil
}

func runEval() (int, error) {
	rep := eval.Run()
	for _, d := range rep.Details {
		fmt.Println(d)
	}
	fmt.Printf("eval: %d of %d gates passed\n", rep.Passed, rep.Cases)
	if !rep.PassedAll() {
		return 1, fmt.Errorf("eval gates failed")
	}
	return 0, nil
}

func runAnalyze(args []string) (int, error) {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	inPath := fs.String("in", "", "readout JSON file")
	outDir := fs.String("out", "", "directory for report.md, report.html, report.json")
	format := fs.String("format", "text", "text, markdown, html, or json")
	if err := fs.Parse(args); err != nil {
		return 2, err
	}
	if *inPath == "" {
		return 2, fmt.Errorf("--in readout.json is required")
	}
	in, err := experiment.Load(*inPath)
	if err != nil {
		return 2, err
	}
	r := analyze.Analyze(in)
	switch *format {
	case "text":
		printResult(r)
	case "markdown":
		fmt.Print(report.Markdown(r))
	case "html":
		fmt.Print(report.HTML(r))
	case "json":
		s, err := report.JSON(r)
		if err != nil {
			return 2, err
		}
		fmt.Print(s)
	default:
		return 2, fmt.Errorf("unknown format %q", *format)
	}
	if *outDir != "" {
		if err := os.MkdirAll(*outDir, 0o755); err != nil {
			return 2, err
		}
		js, err := report.JSON(r)
		if err != nil {
			return 2, err
		}
		files := map[string]string{
			"report.md":   report.Markdown(r),
			"report.html": report.HTML(r),
			"report.json": js,
		}
		for name, content := range files {
			if err := os.WriteFile(filepath.Join(*outDir, name), []byte(content), 0o644); err != nil {
				return 2, err
			}
		}
		fmt.Printf("reports written to %s\n", *outDir)
	}
	if r.Verdict == analyze.Inconclusive {
		return 3, nil
	}
	return 0, nil
}

func runPlan(args []string) error {
	fs := flag.NewFlagSet("plan", flag.ContinueOnError)
	baseline := fs.Float64("baseline", 0, "baseline conversion rate, for example 0.10")
	mean := fs.Float64("mean", 0, "baseline mean for a continuous metric")
	sd := fs.Float64("sd", 0, "standard deviation for a continuous metric")
	lift := fs.Float64("lift", 0, "relative lift to detect, for example 0.05")
	alpha := fs.Float64("alpha", 0.05, "two sided alpha")
	power := fs.Float64("power", 0.80, "target power")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *lift <= 0 {
		return fmt.Errorf("--lift must be positive")
	}
	if *alpha <= 0 || *alpha >= 0.5 || *power <= 0.5 || *power >= 1 {
		return fmt.Errorf("alpha must be in (0, 0.5) and power in (0.5, 1)")
	}
	switch {
	case *baseline > 0 && *baseline < 1:
		target := *baseline * (1 + *lift)
		if target >= 1 {
			return fmt.Errorf("baseline times (1 + lift) must stay below 1")
		}
		n := stats.SampleSizeProportions(*baseline, target, *alpha, *power)
		fmt.Printf("baseline %.4f, target %.4f (%+.2f%% relative)\n", *baseline, target, *lift*100)
		fmt.Printf("per group n: %d (total %d) at alpha %.3g, power %.2f\n", n, 2*n, *alpha, *power)
		fmt.Printf("check power at that n: %.3f\n",
			stats.PowerProportions(*baseline, target, n, n, *alpha))
		for _, days := range []int{7, 14, 28} {
			fmt.Printf("  %d days needs about %d visitors per group per day\n",
				days, int64(math.Ceil(float64(n)/float64(days))))
		}
	case *mean != 0 && *sd > 0:
		diff := math.Abs(*mean) * *lift
		n := stats.SampleSizeMeans(diff, *sd, *alpha, *power)
		fmt.Printf("mean %.4g, sd %.4g, difference to detect %.4g (%+.2f%% relative)\n",
			*mean, *sd, diff, *lift*100)
		fmt.Printf("per group n: %d (total %d) at alpha %.3g, power %.2f\n", n, 2*n, *alpha, *power)
		fmt.Printf("check power at that n: %.3f\n", stats.PowerMeans(diff, *sd, n, n, *alpha))
	default:
		return fmt.Errorf("give --baseline for a rate or --mean with --sd for a continuous metric")
	}
	return nil
}

package actions

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/denkhaus/forgejo-cli/internal/constants"
	"github.com/denkhaus/forgejo-cli/internal/di"
	"github.com/denkhaus/forgejo-cli/internal/output"
	"github.com/denkhaus/forgejo-cli/internal/shared"
	"github.com/urfave/cli/v3"
)

// runLogsCmd returns the `actions runs logs` command (plan 0001 W3).
//
//	Default (no flags)        — fetch the run-level ZIP and print the per-job
//	                           logs concatenated (marker entries surfaced).
//	--save <path>             — write the raw run-level ZIP to <path>.
//	--job <id> [--attempt N]  — fetch a single job's plain-text log (job id from
//	                           `runs jobs`); a run-number is rejected in this mode.
func runLogsCmd() *cli.Command {
	return &cli.Command{
		Name:      constants.Logs,
		Usage:     "Fetch workflow-run logs (run-number from `runs list`)",
		ArgsUsage: "<run-number>",
		Flags: []cli.Flag{
			shared.RepoFlag,
			&cli.StringFlag{Name: "save", Usage: "Write the run-level logs ZIP to <path> instead of printing"},
			&cli.Int64Flag{Name: "job", Usage: "Fetch one job's log by job ID (from `runs jobs`) instead of the whole run"},
			&cli.Int64Flag{Name: "attempt", Usage: "Job attempt (1-based) for --job; 0 = latest"},
		},
		Action: runLogsAction,
	}
}

func runLogsAction(ctx context.Context, cmd *cli.Command) error {
	cmdCtx, err := shared.ParseCommandContext(cmd, false) // run-number optional in --job mode
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	forgejoSvc := di.MustInvoke[shared.ForgejoService](ctx)
	outputSvc := di.MustInvoke[output.OutputService](ctx)

	mode, err := validateLogsFlags(cmd.Int64("job"), cmd.Int64("attempt"), cmd.String("save"), cmd.NArg(), cmd.Args().First())
	if err != nil {
		return cli.Exit(err.Error(), 1)
	}
	if mode.jobID != 0 {
		if err := doGetActionJobLogs(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, mode.jobID, mode.attempt); err != nil {
			return cli.Exit("", 1)
		}
		return nil
	}
	if err := doGetActionRunLogs(outputSvc, forgejoSvc, cmdCtx.Owner, cmdCtx.Repo, mode.runNumber, mode.savePath); err != nil {
		return cli.Exit("", 1)
	}
	return nil
}

// logsMode is the resolved intent of `actions runs logs` after flag validation.
type logsMode struct {
	jobID     int64
	attempt   int64
	runNumber int64  // 0 in --job mode
	savePath  string // run-level only
}

// validateLogsFlags resolves the run-logs flags into a mode, rejecting any
// silently-ignored combination. Extracted from runLogsAction so the guard
// matrix is table-testable.
func validateLogsFlags(jobID, attempt int64, savePath string, narg int, firstArg string) (logsMode, error) {
	if jobID != 0 {
		// --job mode: a job log is keyed by job ID, so the run-level inputs are noise.
		if savePath != "" {
			return logsMode{}, errors.New("--save writes the run-level ZIP and is incompatible with --job")
		}
		if narg > 0 {
			return logsMode{}, errors.New("positional <run-number> is ignored with --job (job logs are keyed by job ID)")
		}
		return logsMode{jobID: jobID, attempt: attempt}, nil
	}
	// run-level mode: <run-number> + optional --save. --attempt is --job-only.
	if attempt != 0 {
		return logsMode{}, errors.New("--attempt only applies to --job")
	}
	if narg == 0 {
		return logsMode{}, errors.New("run-number is required (the # from `runs list`, or use --job <jobID>)")
	}
	runNumber, err := shared.ParseIndex(firstArg)
	if err != nil {
		return logsMode{}, fmt.Errorf("invalid run-number: %s", firstArg)
	}
	return logsMode{runNumber: runNumber, savePath: savePath}, nil
}

// doGetActionJobLogs streams a single job's plain-text log to stdout.
func doGetActionJobLogs(out output.OutputService, svc shared.ForgejoService, owner, repo string, jobID, attempt int64) error {
	r, err := svc.GetActionJobLogs(owner, repo, jobID, attempt)
	if err != nil {
		out.PrintError(err)
		return err
	}
	defer r.Close() //nolint:errcheck // consumed stream; close error not actionable
	if _, err := io.Copy(os.Stdout, r); err != nil {
		out.PrintError(err)
		return err
	}
	return nil
}

// doGetActionRunLogs fetches a run's logs ZIP. With savePath set it writes the
// raw ZIP to that path; otherwise it extracts and prints the per-job log
// entries (surfacing .MISSING/.PARTIAL marker entries so an in-progress or
// empty run is never silent).
func doGetActionRunLogs(out output.OutputService, svc shared.ForgejoService, owner, repo string, runNumber int64, savePath string) error {
	runID, err := shared.ResolveRunID(svc, owner, repo, runNumber)
	if err != nil {
		out.PrintError(err)
		return err
	}
	r, err := svc.GetActionRunLogs(owner, repo, runID)
	if err != nil {
		out.PrintError(err)
		return err
	}
	defer r.Close() //nolint:errcheck // consumed stream; close error not actionable

	// Buffer once: archive/zip needs the central directory and the stream has no
	// Content-Length. Runs are bounded, so this is acceptable.
	body, err := io.ReadAll(r)
	if err != nil {
		out.PrintError(err)
		return err
	}

	if savePath != "" {
		if err := os.WriteFile(savePath, body, 0o644); err != nil {
			out.PrintError(err)
			return err
		}
		return nil
	}
	return printRunLogsZip(os.Stdout, body)
}

// printRunLogsZip extracts a run-logs ZIP to w. Each .log entry is printed under
// a header; .MISSING/.PARTIAL marker entries are surfaced inline so a
// still-running or cleaned-up run is never silently empty.
func printRunLogsZip(w io.Writer, body []byte) error {
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return fmt.Errorf("parsing run-logs ZIP: %w", err)
	}
	entryCount := 0
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		content, rerr := readZipEntry(f)
		if rerr != nil {
			if _, err := fmt.Fprintf(w, "[%s] (unreadable: %s)\n", f.Name, rerr); err != nil {
				return err
			}
			continue
		}
		switch {
		case strings.HasSuffix(f.Name, ".MISSING"), strings.HasSuffix(f.Name, ".PARTIAL"):
			if _, err := fmt.Fprintf(w, "[%s] %s\n", f.Name, strings.TrimRight(string(content), "\r\n")); err != nil {
				return err
			}
		default: // .log or any other content entry — counts as a real printed log
			entryCount++
			if err := writeEntry(w, f.Name, content); err != nil {
				return err
			}
		}
	}
	if entryCount == 0 {
		if _, err := fmt.Fprintln(w, "(no logs yet — run in progress or logs cleaned up)"); err != nil {
			return err
		}
	}
	return nil
}

// writeEntry writes one log entry to w under a ===== name ===== header,
// ensuring a trailing newline.
func writeEntry(w io.Writer, name string, content []byte) error {
	if _, err := fmt.Fprintf(w, "===== %s =====\n", name); err != nil {
		return err
	}
	if _, err := w.Write(content); err != nil {
		return err
	}
	if len(content) == 0 || content[len(content)-1] != '\n' {
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
	}
	return nil
}

func readZipEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close() //nolint:errcheck // consumed stream; close error not actionable
	return io.ReadAll(rc)
}

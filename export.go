// Does:  Writes the same selected history as JSON, Markdown or both.
// Holds: A failed write leaves the prior file at that destination intact.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func writeOutputs(export *Export, cfg *runConfig) (written []string, err error) {
	dir, err := os.OpenRoot(filepath.Dir(cfg.OutputPrefix))
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, dir.Close()) }()
	for _, output := range []struct {
		format, extension string
		write             func(io.Writer) error
	}{
		{"json", ".json", export.writeJSON},
		{"markdown", ".md", export.writeMarkdown},
	} {
		if cfg.Format != "both" && cfg.Format != output.format {
			continue
		}
		path := cfg.OutputPrefix
		if !strings.HasSuffix(strings.ToLower(path), output.extension) {
			path += output.extension
		}
		if err := replaceFile(dir, filepath.Base(path), output.write); err != nil {
			return written, fmt.Errorf("%s: %w", path, err)
		}
		written = append(written, path)
	}
	return written, nil
}

func (export *Export) writeJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(export)
}

func (export *Export) writeMarkdown(w io.Writer) error {
	out := bufio.NewWriter(w)
	if _, err := fmt.Fprintf(out, "# Discord export for channel %s\n\n- Exported at: %s\n- Messages: %d\n",
		export.ChannelID, export.ExportedAt.Format(time.RFC3339), export.MessageCount); err != nil {
		return err
	}
	for i := range export.Messages {
		msg := &export.Messages[i]
		if _, err := fmt.Fprintf(out, "\n## %s — %s (%s)\n\n%s\n\n",
			msg.Timestamp.Format(time.RFC3339Nano), msg.Username, msg.UserID, msg.Content); err != nil {
			return err
		}
	}
	return out.Flush()
}

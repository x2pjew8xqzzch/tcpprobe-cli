package main

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
)

// writeTable renders the results as an aligned plain-text table.
func writeTable(w io.Writer, results []Result) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "TARGET\tSENT\tOK\tLOSS\tMIN\tAVG\tMAX")
	for _, r := range results {
		fmt.Fprintf(tw, "%s\t%d\t%d\t%.0f%%\t%.2f\t%.2f\t%.2f\n",
			r.Target, r.Sent, r.OK, r.Loss*100, r.MinMS, r.AvgMS, r.MaxMS)
	}
	return tw.Flush()
}

// writeJSON streams the result set as indented JSON.
func writeJSON(w io.Writer, results []Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(results)
}

// summaryLine reports how many attempts connected across all targets.
func summaryLine(results []Result) string {
	var sent, ok int
	for _, r := range results {
		sent += r.Sent
		ok += r.OK
	}
	return fmt.Sprintf("%d/%d attempts succeeded", ok, sent)
}

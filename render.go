package main

import (
	"fmt"
	"io"
	"text/tabwriter"
	"time"
)

func RenderTable(w io.Writer, results []Result) {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tSTATUS\tCODE\tLATENCY\tURL")
	healthy := 0
	for _, r := range results {
		status := "FAIL"
		if r.Healthy() {
			status = "OK"
			healthy++
		}
		code := "-"
		if r.StatusCode > 0 {
			code = fmt.Sprintf("%d", r.StatusCode)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", r.Name, status, code, formatLatency(r.Latency), r.URL)
	}
	fmt.Fprintf(tw, "\n%d/%d healthy\n", healthy, len(results))
	_ = tw.Flush()
}

func formatLatency(d time.Duration) string {
	if d <= 0 {
		return "0ms"
	}
	return fmt.Sprintf("%dms", d.Milliseconds())
}

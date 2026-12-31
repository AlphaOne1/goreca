// SPDX-FileCopyrightText: 2027 The goreca contributors.
// SPDX-License-Identifier: MPL-2.0

// Package report renders grading results in various formats.
package report

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/AlphaOne1/goreca/grade"
)

const (
	// MaxMarkdownFindings limits the findings listed per check in the
	// Markdown report; the JSON report always contains all of them.
	MaxMarkdownFindings = 200

	// percent converts ratios into percentages.
	percent = 100
	// textWidth is the width of the dotted lines of the text report.
	textWidth = 32
	// badgePadding is the horizontal padding of a badge text field.
	badgePadding = 10
	// minDots is the minimum number of dots between label and value in the
	// text report, even if the line gets longer than textWidth.
	minDots = 2
)

// tagRE matches HTML tags in the check descriptions.
var tagRE = regexp.MustCompile(`<[^>]+>`)

// DefaultLabel returns the default badge label for a level.
func DefaultLabel(level grade.Level) string {
	if level == grade.LevelClassic || level == "" {
		return "go report"
	}

	return "go report (" + string(level) + ")"
}

// printer writes formatted text and remembers the first write error.
type printer struct {
	out io.Writer
	err error
}

func (p *printer) printf(format string, args ...any) {
	if p.err == nil {
		_, p.err = fmt.Fprintf(p.out, format, args...)
	}
}

func (p *printer) dotLine(left, right string) {
	dots := max(textWidth-len(left)-len(right), minDots)
	p.printf("%s %s %s\n", left, strings.Repeat(".", dots), right)
}

func (p *printer) result() error {
	if p.err != nil {
		return fmt.Errorf("cannot write report: %w", p.err)
	}

	return nil
}

// isRepeat reports whether the check only repeats findings that are already
// contained in the combined golangci-lint check.
func isRepeat(res *grade.Result, score grade.Score) bool {
	return score.Weight == 0 && res.Level != grade.LevelClassic
}

func pct(ratio float64) string {
	return strconv.FormatInt(int64(ratio*percent), 10) + "%"
}

// Text writes the console report known from goreportcard-cli.
func Text(w io.Writer, res *grade.Result, verbose bool) error {
	out := &printer{out: w}

	out.dotLine("Grade", fmt.Sprintf("%s %.1f%%", res.Grade, res.Percent()))
	out.dotLine("Level", string(res.Level))
	out.dotLine("Files", strconv.Itoa(res.Files))
	out.dotLine("Issues", strconv.Itoa(res.Issues))

	for _, score := range res.Checks {
		right := pct(score.Percentage)

		switch {
		case score.Error != "":
			right = "ERROR"
		case score.Weight == 0:
			right += " (info)"
		}

		out.dotLine(score.Name, right)

		if score.Error != "" {
			out.printf("\t%s\n", strings.ReplaceAll(score.Error, "\n", "\n\t"))
		}

		if verbose && !isRepeat(res, score) {
			textFindings(out, score)
		}
	}

	return out.result()
}

func textFindings(out *printer, score grade.Score) {
	for _, summary := range score.FileSummaries {
		if summary.Filename == "" {
			continue
		}

		out.printf("\t%s\n", summary.Filename)

		for _, finding := range summary.Errors {
			out.printf("\t\tLine %d: %s%s\n",
				finding.LineNumber, oneLine(finding.ErrorString), linterSuffix(score, finding))
		}
	}
}

func linterSuffix(score grade.Score, finding grade.Finding) string {
	if finding.Linter == "" || finding.Linter == score.Name {
		return ""
	}

	return " (" + finding.Linter + ")"
}

func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// JSON writes the result as indented JSON.
func JSON(w io.Writer, res *grade.Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")

	if err := enc.Encode(res); err != nil {
		return fmt.Errorf("cannot write JSON report: %w", err)
	}

	return nil
}

// Shields writes a shields.io endpoint description
// (https://shields.io/badges/endpoint-badge).
func Shields(w io.Writer, res *grade.Result, label string) error {
	err := json.NewEncoder(w).Encode(map[string]any{
		"schemaVersion": 1,
		"label":         label,
		"message":       string(res.Grade),
		"color":         color(res.Grade),
	})
	if err != nil {
		return fmt.Errorf("cannot write shields.io endpoint: %w", err)
	}

	return nil
}

// Approximate character widths of Verdana 11px, as used by badges.
const (
	widthNarrow  = 3.8
	widthWide    = 10.5
	widthCapital = 7.8
	widthDefault = 6.7
)

// badgeTextWidth estimates the width of text in Verdana 11px.
func badgeTextWidth(text string) int {
	width := 0.0

	for _, char := range text {
		switch {
		case strings.ContainsRune("iljI.,:;|!'()[] ", char):
			width += widthNarrow
		case strings.ContainsRune("mwMW@", char):
			width += widthWide
		case char >= 'A' && char <= 'Z', char == '+':
			width += widthCapital
		default:
			width += widthDefault
		}
	}

	return int(math.Round(width))
}

// svgTemplate is the badge; arguments: total width, label width, message
// width, label, message, color, label center, message center.
const svgTemplate = `<svg xmlns="http://www.w3.org/2000/svg" width="%[1]d" height="20" role="img"
 aria-label="%[4]s: %[5]s">
<title>%[4]s: %[5]s</title>
<linearGradient id="s" x2="0" y2="100%%">
<stop offset="0" stop-color="#bbb" stop-opacity=".1"/><stop offset="1" stop-opacity=".1"/>
</linearGradient>
<clipPath id="r"><rect width="%[1]d" height="20" rx="3" fill="#fff"/></clipPath>
<g clip-path="url(#r)">
<rect width="%[2]d" height="20" fill="#555"/>
<rect x="%[2]d" width="%[3]d" height="20" fill="%[6]s"/>
<rect width="%[1]d" height="20" fill="url(#s)"/>
</g>
<g fill="#fff" text-anchor="middle" font-family="Verdana,Geneva,DejaVu Sans,sans-serif" font-size="11">
<text x="%[7]d" y="15" fill="#010101" fill-opacity=".3">%[4]s</text><text x="%[7]d" y="14">%[4]s</text>
<text x="%[8]d" y="15" fill="#010101" fill-opacity=".3">%[5]s</text><text x="%[8]d" y="14">%[5]s</text>
</g>
</svg>
`

// center returns the horizontal center (half the width) of a badge field.
func center(offset, width int) int {
	return offset + width/2
}

// SVG writes a flat badge with label and grade.
func SVG(w io.Writer, res *grade.Result, label string) error {
	msg := string(res.Grade)
	labelWidth := badgeTextWidth(label) + badgePadding
	msgWidth := badgeTextWidth(msg) + badgePadding

	_, err := fmt.Fprintf(w, svgTemplate,
		labelWidth+msgWidth, labelWidth, msgWidth,
		html.EscapeString(label), html.EscapeString(msg), hexColor(res.Grade),
		center(0, labelWidth), center(labelWidth, msgWidth))
	if err != nil {
		return fmt.Errorf("cannot write badge: %w", err)
	}

	return nil
}

// Markdown writes a report suited for GitHub step summaries and gists.
func Markdown(w io.Writer, res *grade.Result, label, badgeURL string) error {
	out := &printer{out: w}

	out.printf("# Go Report: %s (%.1f%%)\n\n", res.Grade, res.Percent())

	if badgeURL != "" {
		out.printf("![%s](%s)\n\n", label, badgeURL)
	}

	mdSummary(out, res)
	mdCheckTable(out, res)

	for _, score := range res.Checks {
		if isRepeat(res, score) || score.Error == "" && len(score.FileSummaries) == 0 {
			continue
		}

		mdCheckDetails(out, score)
	}

	return out.result()
}

func mdSummary(out *printer, res *grade.Result) {
	out.printf("| | |\n|---|---|\n")
	out.printf("| Level | `%s` |\n", res.Level)
	out.printf("| Files | %d |\n", res.Files)
	out.printf("| Files with issues | %d |\n", res.Issues)

	if res.GolangciLintVersion != "" {
		out.printf("| golangci-lint | %s |\n", res.GolangciLintVersion)
	}

	out.printf("| goreca | %s |\n", res.GorecaVersion)
	out.printf("| Generated | %s |\n\n", res.GeneratedAt.Format("2006-01-02 15:04:05 MST"))
}

func mdCheckTable(out *printer, res *grade.Result) {
	out.printf("| Check | Weight | Result | Files with findings |\n|---|---:|---:|---:|\n")

	for _, score := range res.Checks {
		result := fmt.Sprintf("%.1f%%", score.Percentage*percent)
		if score.Error != "" {
			result = "**error**"
		}

		weight := fmt.Sprintf("%.0f%%", score.Weight*percent)
		if score.Weight == 0 {
			weight = "info"
		}

		out.printf("| %s | %s | %s | %d |\n", score.Name, weight, result, countFiles(score))
	}

	out.printf("\n")
}

func mdCheckDetails(out *printer, score grade.Score) {
	out.printf("<details><summary><b>%s</b> (%d files)</summary>\n\n", score.Name, countFiles(score))
	out.printf("%s\n\n", strings.TrimSpace(tagRE.ReplaceAllString(score.Description, "")))

	if score.Error != "" {
		out.printf("```\n%s\n```\n\n", score.Error)
	}

	written := 0

	for _, summary := range score.FileSummaries {
		if summary.Filename == "" {
			if score.Name == "license" {
				out.printf("No license file found, see %s\n\n", summary.FileURL)
			}

			continue
		}

		if written >= MaxMarkdownFindings {
			out.printf("\n… more findings in the JSON report\n")

			break
		}

		written = mdFile(out, score, summary, written)
	}

	out.printf("\n</details>\n\n")
}

// mdFile writes the findings of one file and returns the updated number of
// written findings.
func mdFile(out *printer, score grade.Score, summary grade.FileSummary, written int) int {
	name := "`" + summary.Filename + "`"
	if summary.FileURL != "" {
		name = "[" + summary.Filename + "](" + summary.FileURL + ")"
	}

	out.printf("- %s\n", name)

	for _, finding := range summary.Errors {
		if written >= MaxMarkdownFindings {
			break
		}

		written++

		line := fmt.Sprintf("L%d", finding.LineNumber)
		if summary.FileURL != "" && finding.LineNumber > 0 {
			line = fmt.Sprintf("[L%d](%s#L%d)", finding.LineNumber, summary.FileURL, finding.LineNumber)
		}

		out.printf("  - %s: %s%s\n", line, escapeMD(oneLine(finding.ErrorString)), linterSuffix(score, finding))
	}

	return written
}

func countFiles(score grade.Score) int {
	count := 0

	for _, summary := range score.FileSummaries {
		if summary.Filename != "" {
			count++
		}
	}

	return count
}

func escapeMD(text string) string {
	return strings.NewReplacer(
		"<", "&lt;", ">", "&gt;", "|", `\|`, "*", `\*`, "_", `\_`, "`", "\\`",
	).Replace(text)
}

// color returns the badge color of the grade (shields.io color names,
// following the goreportcard badge colors).
func color(mark grade.Mark) string {
	switch mark {
	case grade.MarkAPlus:
		return "brightgreen"
	case grade.MarkA:
		return "green"
	case grade.MarkB:
		return "yellowgreen"
	case grade.MarkC:
		return "yellow"
	case grade.MarkD:
		return "orange"
	case grade.MarkE, grade.MarkF:
		return "red"
	default:
		return "lightgrey"
	}
}

// hexColor returns the badge color of the grade as hex value.
func hexColor(mark grade.Mark) string {
	switch mark {
	case grade.MarkAPlus:
		return "#4c1"
	case grade.MarkA:
		return "#97ca00"
	case grade.MarkB:
		return "#a4a61d"
	case grade.MarkC:
		return "#dfb317"
	case grade.MarkD:
		return "#fe7d37"
	case grade.MarkE, grade.MarkF:
		return "#e05d44"
	default:
		return "#9f9f9f"
	}
}

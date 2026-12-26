package lootkit

import (
	"fmt"
	"strconv"
	"strings"
)

// node is one line of an explained table and the lines nested under it.
type node struct {
	label    string
	children []node
}

// explainer is implemented by every built in entry.
type explainer interface {
	explain() node
}

// explainEntry describes any entry: built in entries describe themselves,
// custom ones fall back to their String method, then to their type name.
func explainEntry(e any) node {
	switch e := e.(type) {
	case explainer:
		return e.explain()
	case fmt.Stringer:
		return node{label: e.String()}
	default:
		return node{label: fmt.Sprintf("%T", e)}
	}
}

// formatPercent prints a probability as a percentage with up to four
// significant digits: 0.015 prints 1.5%, 1/3 prints 33.33%.
func formatPercent(f float64) string {
	return strconv.FormatFloat(f*100, 'g', 4, 64) + "%"
}

// Explain renders a table as an indented tree, one line per entry, two
// spaces per level, every line ending in a newline: the odds a game would
// publish on its drop rate page. It shows the local odds of each branch: a
// chance's probability, each choice's share of its OneOf, each amount's
// distribution. Items print with fmt.Sprint, so a
// String method controls how they read. The format is stable, so callers
// can commit it as a golden:
//
//	chance 1.5%
//	  one of
//	    95% classic
//	    5% rare
func Explain[T any](e Entry[T]) string {
	var b strings.Builder
	render(&b, explainEntry(e), 0)
	return b.String()
}

func render(b *strings.Builder, n node, depth int) {
	b.WriteString(strings.Repeat("  ", depth))
	b.WriteString(n.label)
	b.WriteByte('\n')
	for _, c := range n.children {
		render(b, c, depth+1)
	}
}

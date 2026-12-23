package main

import (
	"regexp"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// codePalette colours Go as GitHub's light and dark themes do.
type codePalette struct {
	plain, pkg, fn, typ, field, str, num, keyword style.Color
}

var (
	lightCode = codePalette{
		plain: style.Hex("#1F2328"), pkg: style.Hex("#57606A"), fn: style.Hex("#8250DF"), typ: style.Hex("#953800"),
		field: style.Hex("#0550AE"), str: style.Hex("#0A3069"), num: style.Hex("#0550AE"), keyword: style.Hex("#CF222E"),
	}
	darkCode = codePalette{
		plain: style.Hex("#E6EDF3"), pkg: style.Hex("#8B949E"), fn: style.Hex("#D2A8FF"), typ: style.Hex("#FFA657"),
		field: style.Hex("#79C0FF"), str: style.Hex("#A5D6FF"), num: style.Hex("#79C0FF"), keyword: style.Hex("#FF7B72"),
	}
)

var goToken = regexp.MustCompile(`"[^"]*"|[0-9]+(?:\.[0-9]+)?|[A-Za-z_][A-Za-z0-9_]*|\s+|.`)

// packages are the package names the gallery's code uses.
var packages = map[string]bool{"kubai": true, "ui": true, "s": true}

// codePaletteFor is the palette of the appearance the window shows.
func codePaletteFor(dark bool) codePalette {
	if dark {
		return darkCode
	}
	return lightCode
}

// highlight splits the Go code the gallery writes into spans coloured by what each token is: a package, a function or method called, a type or constant, a field, a string, a number or true and false.
func highlight(code string, pal codePalette) []ui.Span {
	toks := goToken.FindAllString(code, -1)
	next := func(i int) string {
		for j := i + 1; j < len(toks); j++ {
			if strings.TrimSpace(toks[j]) != "" {
				return toks[j]
			}
		}
		return ""
	}
	// The colours of the run being built, so that neighbours of one colour join: the text has few
	// spans, and the shape of one run's style is kept rather than taken apart.
	spans := make([]ui.Span, 0, len(toks))
	var last style.Color
	for i, tok := range toks {
		col := pal.plain
		switch {
		case strings.HasPrefix(tok, `"`):
			col = pal.str
		case tok[0] >= '0' && tok[0] <= '9':
			col = pal.num
		case tok == "true" || tok == "false":
			col = pal.keyword
		case isIdent(tok):
			switch n := next(i); {
			case packages[tok] && n == ".":
				col = pal.pkg
			case n == "(":
				col = pal.fn
			case n == ":":
				col = pal.field
			case tok[0] >= 'A' && tok[0] <= 'Z':
				col = pal.typ
			}
		}
		if k := len(spans) - 1; k >= 0 && last == col {
			spans[k].Text += tok
			continue
		}
		last = col
		spans = append(spans, ui.Span{Text: tok, Style: style.TextColor(col)})
	}
	return spans
}

func isIdent(s string) bool {
	c := s[0]
	return c == '_' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

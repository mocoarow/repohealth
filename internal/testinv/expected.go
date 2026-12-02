package testinv

import (
	"go/ast"
	"go/scanner"
	"go/token"
	"strings"
)

const (
	expectedArgSecond = 1
	expectedArgThird  = 2
)

// expectedArgPos is the position of the expected argument, counting t as 0; zero means none.
func expectedArgPos(kind string) int {
	switch kind {
	case "Equal", "EqualValues", "Exactly", "JSONEq", "YAMLEq", "ElementsMatch", "NotEqual":
		return expectedArgSecond
	case "ErrorIs", "NotErrorIs", "ErrorAs", "ErrorContains", "EqualError", "Len", "Contains", "NotContains", "Subset":
		return expectedArgThird
	default:
		return 0
	}
}

func (sc fileScope) expectedArg(kind string, call *ast.CallExpr) string {
	pos := expectedArgPos(kind)
	if pos == 0 || pos >= len(call.Args) {
		return ""
	}

	return sc.exprString(call.Args[pos])
}

type exprToken struct {
	tok token.Token
	lit string
}

func (t exprToken) isWord() bool {
	return t.tok.IsLiteral() || t.tok.IsKeyword()
}

func isClosing(tok token.Token) bool {
	return tok == token.RBRACE || tok == token.RPAREN || tok == token.RBRACK
}

func scanTokens(seg []byte) []exprToken {
	var s scanner.Scanner

	s.Init(token.NewFileSet().AddFile("", -1, len(seg)), seg, nil, 0)

	toks := []exprToken{}

	for {
		_, tok, lit := s.Scan()
		if tok == token.EOF {
			return toks
		}

		if tok == token.SEMICOLON {
			continue
		}

		if lit == "" {
			lit = tok.String()
		}

		if n := len(toks); n > 0 && toks[n-1].tok == token.COMMA && isClosing(tok) {
			toks = toks[:n-1]
		}

		toks = append(toks, exprToken{tok: tok, lit: lit})
	}
}

// exprString renders expr from its tokens so that line breaks, comments and alignment do not matter.
func (sc fileScope) exprString(expr ast.Expr) string {
	start := sc.fset.Position(expr.Pos()).Offset
	end := sc.fset.Position(expr.End()).Offset

	var out strings.Builder

	prevWord := false

	for _, t := range scanTokens(sc.src[start:end]) {
		if t.isWord() && prevWord {
			out.WriteByte(' ')
		}

		out.WriteString(t.lit)

		prevWord = t.isWord()
	}

	return out.String()
}

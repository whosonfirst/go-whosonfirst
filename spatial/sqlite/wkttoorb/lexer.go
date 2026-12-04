package wkttoorb

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"unicode"
)

type tokenType int

const (
	// Separator

	// LeftParen is the "(" token.
	LeftParen tokenType = iota
	// RightParen is the ")" token.
	RightParen
	// Comma is the "," token.
	Comma

	// Keyword

	// Empty is the "EMPTY" keyword token.
	Empty
	// Z is the "Z" dimension keyword token.
	Z
	// M is the "M" dimension keyword token.
	M
	// ZM is the "ZM" dimension keyword token.
	ZM

	// Geometry type

	// Point is the "POINT" geometry type token.
	Point
	// Linestring is the "LINESTRING" geometry type token.
	Linestring
	// Polygon is the "POLYGON" geometry type token.
	Polygon
	// Multipoint is the "MULTIPOINT" geometry type token.
	Multipoint
	// MultilineString is the "MULTILINESTRING" geometry type token.
	MultilineString
	// MultiPolygon is the "MULTIPOLYGON" geometry type token.
	MultiPolygon

	// Values

	// Float is a floating point number token.
	Float

	// Eof

	// Eof is the end-of-input token.
	Eof
)

// eof is used to simplify treatment of file end
const eof = rune(0)

// Token is a lexical token: its type, text and position in the input.
type Token struct {
	ttype  tokenType
	lexeme string
	pos    int
}

// Lexer splits WKT text in to Tokens.
type Lexer struct {
	reader *bufio.Reader

	pos int
}

// NewLexer returns a new Lexer reading from reader.
func NewLexer(reader io.Reader) *Lexer {
	return &Lexer{
		reader: bufio.NewReader(reader),
	}
}

// getToken add a parsed token to the token list
func (l *Lexer) getToken(ttype tokenType, lexeme string) Token {
	t := Token{ttype, lexeme, l.pos}
	l.pos += len(lexeme)
	return t
}

func (l *Lexer) read() rune {
	ch, _, err := l.reader.ReadRune()
	if err != nil {
		return eof
	}
	return ch
}

func (l *Lexer) unread() {
	_ = l.reader.UnreadRune()
}

func (l *Lexer) peek() rune {
	ch, _, err := l.reader.ReadRune()
	if err != nil {
		ch = eof
	}
	l.reader.UnreadRune()
	return ch
}

// scanToLowerWord scan a word and returns its value in lower letters
func (l *Lexer) scanToLowerWord(r rune) string {
	var buf bytes.Buffer
	buf.WriteRune(unicode.ToLower(r))
	r = l.read()
	for unicode.IsLetter(r) {
		buf.WriteRune(unicode.ToLower(r))
		r = l.read()
	}
	l.unread()
	return buf.String()
}

// scanFloat scan a string representing a float
func (l *Lexer) scanFloat(r rune) string {
	var buf bytes.Buffer
	buf.WriteRune(r)
	r = l.read()
	for isFloatRune(r) {
		buf.WriteRune(r)
		r = l.read()
	}
	l.unread()
	return buf.String()
}

// scanToken scans the next lexeme
// return false is eof is reached true otherwise
// error is non nil only in case of unexpected character or word
func (l *Lexer) scanToken() (Token, error) {
	r := l.read()
	switch {
	case unicode.IsSpace(r):
		l.pos++
		return l.scanToken()
	case r == '(':
		return l.getToken(LeftParen, "("), nil
	case r == ')':
		return l.getToken(RightParen, ")"), nil
	case r == ',':
		return l.getToken(Comma, ","), nil
	case unicode.IsLetter(r):
		w := l.scanToLowerWord(r)
		switch w {
		case "empty":
			return l.getToken(Empty, "empty"), nil
		case "z":
			return l.getToken(Z, "z"), nil
		case "m":
			return l.getToken(M, "m"), nil
		case "zm":
			return l.getToken(ZM, "zm"), nil
		case "point":
			return l.getToken(Point, "point"), nil
		case "linestring":
			return l.getToken(Linestring, "linestring"), nil
		case "polygon":
			return l.getToken(Polygon, "polygon"), nil
		case "multipoint":
			return l.getToken(Multipoint, "multipoint"), nil
		case "multilinestring":
			return l.getToken(MultilineString, "multilinestring"), nil
		case "multipolygon":
			return l.getToken(MultiPolygon, "multipolygon"), nil
		default:
			return Token{}, fmt.Errorf("Unexpected word %s on character %d", w, l.pos)
		}
	case beginFloat(r):
		w := l.scanFloat(r)
		return l.getToken(Float, w), nil
	case r == eof:
		return l.getToken(Eof, ""), nil
	default:
		return Token{}, fmt.Errorf("Unexpected rune %s on character %d", string(r), l.pos)
	}
}

func beginFloat(r rune) bool {
	return r == '-' || r == '.' || unicode.IsNumber(r)
}

func isFloatRune(r rune) bool {
	return beginFloat(r) || r == 'e'
}

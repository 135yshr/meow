package lexer_test

import (
	"slices"
	"testing"

	"github.com/135yshr/meow/pkg/dialect"
	"github.com/135yshr/meow/pkg/lexer"
	"github.com/135yshr/meow/pkg/token"
)

func collect(l *lexer.Lexer) []token.Token {
	var tokens []token.Token
	for tok := range l.Tokens() {
		tokens = append(tokens, tok)
		if tok.Type == token.EOF {
			break
		}
	}
	return tokens
}

func TestKeywords(t *testing.T) {
	input := `nyan meow bring sniff scratch purr paw nya lick picky curl peek hiss nab flaunt catnap yarn hairball`
	l := lexer.New(input, "test.nyan")
	tokens := collect(l)
	expected := []token.TokenType{
		token.LET, token.FUNC, token.RETIRED, token.IF, token.ELSE,
		token.RETIRED, token.LAMBDA, token.PRINT, token.MAP, token.FILTER,
		token.REDUCE, token.MATCH, token.FAIL, token.IMPORT, token.EXPORT,
		token.RETIRED, token.TRUE, token.FALSE, token.EOF,
	}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
	for i, tok := range tokens {
		if tok.Type != expected[i] {
			t.Errorf("token[%d]: expected %v, got %v (%q)", i, expected[i], tok.Type, tok.Literal)
		}
	}
}

func TestOperators(t *testing.T) {
	input := `+ - * / % = == != < > <= >= && || ! |=| ~> .. =>`
	l := lexer.New(input, "test.nyan")
	tokens := collect(l)
	expected := []struct {
		typ token.TokenType
		lit string
	}{
		{token.PLUS, "+"}, {token.MINUS, "-"}, {token.STAR, "*"},
		{token.SLASH, "/"}, {token.PERCENT, "%"}, {token.ASSIGN, "="},
		{token.EQ, "=="}, {token.NEQ, "!="}, {token.LT, "<"},
		{token.GT, ">"}, {token.LTE, "<="}, {token.GTE, ">="},
		{token.AND, "&&"}, {token.OR, "||"}, {token.NOT, "!"},
		{token.PIPE, "|=|"}, {token.TILDEARROW, "~>"},
		{token.DOTDOT, ".."}, {token.ARROW, "=>"}, {token.EOF, ""},
	}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
	for i, tt := range expected {
		if tokens[i].Type != tt.typ || tokens[i].Literal != tt.lit {
			t.Errorf("token[%d]: expected (%v, %q), got (%v, %q)", i, tt.typ, tt.lit, tokens[i].Type, tokens[i].Literal)
		}
	}
}

func TestLiterals(t *testing.T) {
	input := `42 3.14 "hello world" myVar _under`
	l := lexer.New(input, "test.nyan")
	tokens := collect(l)
	tests := []struct {
		typ token.TokenType
		lit string
	}{
		{token.INT, "42"},
		{token.FLOAT, "3.14"},
		{token.STRING, "hello world"},
		{token.IDENT, "myVar"},
		{token.IDENT, "_under"},
		{token.EOF, ""},
	}
	if len(tokens) != len(tests) {
		t.Fatalf("expected %d tokens, got %d", len(tests), len(tokens))
	}
	for i, tt := range tests {
		if tokens[i].Type != tt.typ || tokens[i].Literal != tt.lit {
			t.Errorf("token[%d]: expected (%v, %q), got (%v, %q)", i, tt.typ, tt.lit, tokens[i].Type, tokens[i].Literal)
		}
	}
}

func TestHelloWorld(t *testing.T) {
	input := `nyan name = "Nyantyu"
nya(name)`
	l := lexer.New(input, "hello.nyan")
	tokens := collect(l)
	expected := []token.TokenType{
		token.LET, token.IDENT, token.ASSIGN, token.STRING, token.NEWLINE,
		token.PRINT, token.LPAREN, token.IDENT, token.RPAREN, token.EOF,
	}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
	for i, tok := range tokens {
		if tok.Type != expected[i] {
			t.Errorf("token[%d]: expected %v, got %v (%q)", i, expected[i], tok.Type, tok.Literal)
		}
	}
}

func TestDotToken(t *testing.T) {
	input := `file.snoop`
	l := lexer.New(input, "test.nyan")
	tokens := collect(l)
	expected := []struct {
		typ token.TokenType
		lit string
	}{
		{token.IDENT, "file"},
		{token.DOT, "."},
		{token.IDENT, "snoop"},
		{token.EOF, ""},
	}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
	for i, tt := range expected {
		if tokens[i].Type != tt.typ || tokens[i].Literal != tt.lit {
			t.Errorf("token[%d]: expected (%v, %q), got (%v, %q)", i, tt.typ, tt.lit, tokens[i].Type, tokens[i].Literal)
		}
	}
}

func TestDotDotStillWorks(t *testing.T) {
	input := `1..10`
	l := lexer.New(input, "test.nyan")
	tokens := collect(l)
	expected := []struct {
		typ token.TokenType
		lit string
	}{
		{token.INT, "1"},
		{token.DOTDOT, ".."},
		{token.INT, "10"},
		{token.EOF, ""},
	}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
	for i, tt := range expected {
		if tokens[i].Type != tt.typ || tokens[i].Literal != tt.lit {
			t.Errorf("token[%d]: expected (%v, %q), got (%v, %q)", i, tt.typ, tt.lit, tokens[i].Type, tokens[i].Literal)
		}
	}
}

func TestColonToken(t *testing.T) {
	input := `{"key": 42}`
	l := lexer.New(input, "test.nyan")
	tokens := collect(l)
	expected := []struct {
		typ token.TokenType
		lit string
	}{
		{token.LBRACE, "{"},
		{token.STRING, "key"},
		{token.COLON, ":"},
		{token.INT, "42"},
		{token.RBRACE, "}"},
		{token.EOF, ""},
	}
	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
	for i, tt := range expected {
		if tokens[i].Type != tt.typ || tokens[i].Literal != tt.lit {
			t.Errorf("token[%d]: expected (%v, %q), got (%v, %q)", i, tt.typ, tt.lit, tokens[i].Type, tokens[i].Literal)
		}
	}
}

func TestComments(t *testing.T) {
	input := `# line comment
nyan x = 1
-~ block
comment ~-
nyan y = 2`
	l := lexer.New(input, "test.nyan")
	var nonComment []token.Token
	for tok := range l.Tokens() {
		if tok.Type != token.COMMENT {
			nonComment = append(nonComment, tok)
		}
		if tok.Type == token.EOF {
			break
		}
	}
	expected := []token.TokenType{
		token.NEWLINE, token.LET, token.IDENT, token.ASSIGN, token.INT, token.NEWLINE,
		token.NEWLINE, token.LET, token.IDENT, token.ASSIGN, token.INT, token.EOF,
	}
	if len(nonComment) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(nonComment))
	}
	for i, tok := range nonComment {
		if tok.Type != expected[i] {
			t.Errorf("token[%d]: expected %v, got %v", i, expected[i], tok.Type)
		}
	}
}

func TestMeowLexesNyanAsLetAndLetAsAName(t *testing.T) {
	var got []token.TokenType
	for tok := range lexer.New("nyan let", "t.nyan").Tokens() {
		got = append(got, tok.Type)
	}
	want := []token.TokenType{token.LET, token.IDENT, token.EOF}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestADialectSpellsItsCommentsAndPipe(t *testing.T) {
	d := &dialect.Dialect{LineComment: "//", BlockOpen: "/*", BlockClose: "*/", Pipe: "|>"}
	var got []token.Token
	for tok := range lexer.NewWithDialect("a |> b / c // note\n/* block */ # x", "t", d).Tokens() {
		got = append(got, tok)
	}
	wantTypes := []token.TokenType{token.IDENT, token.PIPE, token.IDENT, token.SLASH, token.IDENT,
		token.COMMENT, token.NEWLINE, token.COMMENT, token.ILLEGAL, token.IDENT, token.EOF}
	var types []token.TokenType
	for _, tok := range got {
		types = append(types, tok.Type)
	}
	if !slices.Equal(types, wantTypes) {
		t.Fatalf("got %v, want %v", types, wantTypes)
	}
	if got[5].Literal != "// note" || got[5].BlockComment {
		t.Errorf("line comment = %q (block %v), want %q", got[5].Literal, got[5].BlockComment, "// note")
	}
	if got[7].Literal != " block " || !got[7].BlockComment {
		t.Errorf("block comment = %q (block %v), want %q", got[7].Literal, got[7].BlockComment, " block ")
	}
}

package highlighting

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
)

var SharkScriptLexer = chroma.MustNewLexer(
	&chroma.Config{Name: "SharkScript", Aliases: []string{"shark"}, Filenames: []string{"*.shark"}},
	func() chroma.Rules {
		return chroma.Rules{
			"root": {
				{Pattern: `(?i)\b(SET|INCREMENT|LOOP|PARALLEL|WHILE|IF|PRINT|CALL|BLOCK|EXEC|HTTP|SPOOF|REDIRECT|GET_ISP|SLEEP|LOG|TIME|TIMER_START|TIMER_END|ENDLOOP|GET|POST|AND|OR|CONTAINS|ALERT|BashKILL_PID|MALICIOUS)\b`, Type: chroma.Keyword},
				{Pattern: `(?i)%[A-Z0-9_]+%`, Type: chroma.NameVariable},
				{Pattern: `\b[0-9]+(\.[0-9]+)?(ms|s|min)?\b`, Type: chroma.Number},
				{Pattern: `"(?:\\.|[^"])*"`, Type: chroma.String},
				{Pattern: `(#|//).*`, Type: chroma.Comment},
				{Pattern: `\s+`, Type: chroma.Text},
				{Pattern: `.`, Type: chroma.Text},
			},
		}
	},
)

var ansiRegex = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

var (
	theme     = styles.Get("dracula")
	formatter = formatters.Get("terminal256")
)

func init() {
	lexers.Register(SharkScriptLexer)
}

func GetLexer(filename string) chroma.Lexer {
	baseName := filepath.Base(filename)
	lexer := lexers.Match(baseName)
	if lexer == nil && strings.HasSuffix(filename, ".shark") {
		lexer = lexers.Get("SharkScript")
	}
	if lexer == nil {
		lexer = lexers.Fallback
	}
	return lexer
}

func Highlight(content string, lexer chroma.Lexer) string {
	content = ansiRegex.ReplaceAllString(content, "")

	if lexer == nil {
		lexer = lexers.Fallback
	}

	iterator, _ := lexer.Tokenise(nil, content)
	var sb strings.Builder
	_ = formatter.Format(&sb, theme, iterator)
	return sb.String()
}

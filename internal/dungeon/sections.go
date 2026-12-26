package dungeon

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"strings"
)

// Section é um pedaço do arquivo que vira uma câmara: uma função, uma classe, um título de markdown.
type Section struct {
	Name  string
	Start int // linha onde começa (1 = primeira)
	Lines int
}

const (
	maxSections = 14
	chunkLines  = 40 // pra arquivo que a gente não sabe ler
)

// cada regex tem um grupo com o nome da seção
var sectionRules = map[string][]*regexp.Regexp{
	".go": {
		regexp.MustCompile(`^func (?:\([^)]*\) )?(\w+)`),
		regexp.MustCompile(`^type (\w+)`),
	},
	".py": {regexp.MustCompile(`^(?:async )?(?:def|class) (\w+)`)},
	".js": jsRules, ".ts": jsRules, ".jsx": jsRules, ".tsx": jsRules, ".mjs": jsRules,
	".c": cRules, ".h": cRules, ".cpp": cRules, ".cc": cRules, ".hpp": cRules,
	".rs":   {regexp.MustCompile(`^\s*(?:pub(?:\([^)]*\))? )?(?:fn|struct|enum|trait|impl(?:<[^>]*>)?) (\w+)`)},
	".java": {regexp.MustCompile(`^\s*(?:public |private |protected )?(?:static )?(?:class|interface|enum|record) (\w+)`)},
	".sh":   shRules, ".bash": shRules, ".zsh": shRules,
	".lua": {regexp.MustCompile(`^\s*(?:local )?function ([\w.:]+)`)},
	".qml": {regexp.MustCompile(`^\s*function (\w+)`), regexp.MustCompile(`^(\w+)\s*\{`)},
	".md":  {regexp.MustCompile(`^#{1,3} (.+)`)},
}

var (
	jsRules = []*regexp.Regexp{
		regexp.MustCompile(`^(?:export )?(?:default )?(?:async )?function\*? (\w+)`),
		regexp.MustCompile(`^(?:export )?(?:const|let) (\w+) = (?:async )?(?:\(|function)`),
		regexp.MustCompile(`^(?:export )?(?:default )?class (\w+)`),
	}
	cRules = []*regexp.Regexp{
		regexp.MustCompile(`^[A-Za-z_][\w\s\*:<>,]*?\b(\w+)\s*\([^;]*$`),
		regexp.MustCompile(`^(?:typedef )?struct (\w+)`),
	}
	shRules = []*regexp.Regexp{
		regexp.MustCompile(`^(?:function )?([\w-]+)\s*\(\)\s*\{?`),
		regexp.MustCompile(`^function ([\w-]+)`),
	}
	cKeywords = map[string]bool{"if": true, "for": true, "while": true, "switch": true, "return": true, "else": true}
)

// Sections divide o conteúdo do arquivo nas câmaras dele.
func Sections(filePath string, content []byte) []Section {
	lines := strings.Split(strings.TrimRight(string(content), "\n"), "\n")
	if len(content) == 0 || bytes.IndexByte(content, 0) >= 0 {
		return []Section{{Name: "vazio", Start: 1, Lines: max(1, len(lines))}}
	}

	rules := sectionRules[strings.ToLower(path.Ext(filePath))]
	var starts []Section
	for i, l := range lines {
		for _, re := range rules {
			m := re.FindStringSubmatch(l)
			if m == nil || cKeywords[m[1]] {
				continue
			}
			starts = append(starts, Section{Name: strings.TrimSpace(m[1]), Start: i + 1})
			break
		}
	}

	if len(starts) == 0 {
		return chunks(len(lines))
	}

	// o que vem antes da primeira seção (imports, package...) vira o "topo"
	if starts[0].Start > 4 {
		starts = append([]Section{{Name: "topo", Start: 1}}, starts...)
	} else {
		starts[0].Start = 1
	}
	for i := range starts {
		end := len(lines) + 1
		if i+1 < len(starts) {
			end = starts[i+1].Start
		}
		starts[i].Lines = end - starts[i].Start
	}
	return merge(starts)
}

// Blocks divide um arquivo que não dá pra ler (ficou fora do pacote) só pelo número de linhas.
func Blocks(lines int) []Section { return chunks(max(1, lines)) }

func chunks(total int) []Section {
	size := max(chunkLines, (total+maxSections-1)/maxSections)
	var out []Section
	for start := 1; start <= total; start += size {
		n := min(size, total-start+1)
		out = append(out, Section{Name: fmt.Sprintf("linhas %d-%d", start, start+n-1), Start: start, Lines: n})
	}
	return out
}

// arquivo com função demais: vai juntando o par de vizinhas menor até sobrar maxSections.
// Assim as funções grandes ficam sozinhas e com nome próprio.
func merge(s []Section) []Section {
	type group struct {
		first, last string
		Section
	}
	gs := make([]group, len(s))
	for i, x := range s {
		gs[i] = group{x.Name, x.Name, x}
	}

	for len(gs) > maxSections {
		best := 0
		for i := 1; i < len(gs)-1; i++ {
			if gs[i].Lines+gs[i+1].Lines < gs[best].Lines+gs[best+1].Lines {
				best = i
			}
		}
		a, b := gs[best], gs[best+1]
		a.last, a.Lines = b.last, a.Lines+b.Lines
		gs = append(gs[:best], append([]group{a}, gs[best+2:]...)...)
	}

	out := make([]Section, len(gs))
	for i, g := range gs {
		out[i] = g.Section
		if g.first != g.last {
			out[i].Name = g.first + " … " + g.last
		}
	}
	return out
}

package lang

import "strings"

// Known contains popular GitHub languages (lowercase).
var Known = []string{
	"c", "c#", "c++", "clojure", "coffeescript", "css", "dart", "elixir",
	"elm", "erlang", "go", "groovy", "haskell", "html", "java", "javascript",
	"json", "julia", "kotlin", "lua", "makefile", "markdown", "matlab",
	"nix", "objective-c", "ocaml", "perl", "php", "powershell", "python",
	"r", "ruby", "rust", "scala", "shell", "swift", "typescript", "verilog",
	"vhdl", "vim script", "vue", "zig",
}

// Suggest returns the closest known language if the input looks like a typo.
// Returns "" if the input already matches or no close match is found.
func Suggest(input string) string {
	lower := strings.ToLower(input)
	for _, k := range Known {
		if k == lower {
			return ""
		}
	}
	best := ""
	bestDist := 3 // max edit distance to consider
	for _, k := range Known {
		d := levenshtein(lower, k)
		if d > 0 && d < bestDist {
			bestDist = d
			best = k
		}
	}
	return best
}

// CheckAll returns a map of typo → suggestion for any unrecognized languages.
func CheckAll(languages []string) map[string]string {
	fixes := map[string]string{}
	for _, l := range languages {
		if s := Suggest(l); s != "" {
			fixes[l] = s
		}
	}
	return fixes
}

func levenshtein(a, b string) int {
	la, lb := len(a), len(b)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}

	prev := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}

	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			ins := curr[j-1] + 1
			del := prev[j] + 1
			sub := prev[j-1] + cost
			curr[j] = min(ins, min(del, sub))
		}
		prev, curr = curr, prev
	}
	return prev[lb]
}

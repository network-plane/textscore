package textscore

import (
	"sort"
	"strings"
	"unicode"
)

// Metric identifies a scoring metric to use.
type Metric string

const (
	MetricLevenshtein Metric = "levenshtein"
	MetricJaccard     Metric = "jaccard"
	MetricDice        Metric = "dice"
	MetricHybrid      Metric = "hybrid"
)

// Options control normalization and metric-specific behavior.
type Options struct {
	Normalize         bool
	CaseFold          bool
	StripPunct        bool
	CollapseSpace     bool
	DropCompanySuffix bool
	MaxDistance       int
	NgramSize         int
	Weights           map[Metric]float64
}

// Scored is a value associated with a similarity score.
type Scored struct {
	Value string
	Score float64
}

// Distance returns an integer Levenshtein distance and whether it is within MaxDistance.
func Distance(a, b string, opts Options) (int, bool) {
	aNorm := normalize(a, opts)
	bNorm := normalize(b, opts)
	dist := levenshteinDistance([]rune(aNorm), []rune(bNorm))

	if opts.MaxDistance > 0 && dist > opts.MaxDistance {
		return dist, false
	}
	return dist, true
}

// Similarity returns a similarity score in [0,1].
func Similarity(a, b string, metric Metric, opts Options) float64 {
	aNorm := normalize(a, opts)
	bNorm := normalize(b, opts)

	switch metric {
	case MetricLevenshtein:
		return levenshteinSimilarity(aNorm, bNorm)
	case MetricJaccard:
		return jaccardTokens(aNorm, bNorm)
	case MetricDice:
		return diceTokens(aNorm, bNorm)
	case MetricHybrid:
		return hybridSimilarity(aNorm, bNorm, opts)
	default:
		return jaccardTokens(aNorm, bNorm)
	}
}

// Rank returns candidates sorted by descending similarity to query.
func Rank(query string, candidates []string, metric Metric, opts Options) []Scored {
	if len(candidates) == 0 {
		return nil
	}
	out := make([]Scored, 0, len(candidates))
	for _, c := range candidates {
		score := Similarity(query, c, metric, opts)
		if score <= 0 {
			continue
		}
		out = append(out, Scored{Value: c, Score: score})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].Value < out[j].Value
		}
		return out[i].Score > out[j].Score
	})
	return out
}

// --- normalization helpers ---

func normalize(s string, opts Options) string {
	if !opts.Normalize {
		return s
	}

	if opts.CaseFold {
		s = strings.ToLower(s)
	}

	if opts.StripPunct {
		var b strings.Builder
		for _, r := range s {
			if unicode.IsPunct(r) || unicode.IsSymbol(r) {
				b.WriteRune(' ')
			} else {
				b.WriteRune(r)
			}
		}
		s = b.String()
	}

	if opts.CollapseSpace {
		fields := strings.Fields(s)
		s = strings.Join(fields, " ")
	}

	if opts.DropCompanySuffix {
		s = dropCompanySuffix(s)
	}

	return s
}

func dropCompanySuffix(s string) string {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return s
	}

	suffixes := map[string]struct{}{
		"inc":       {},
		"inc.":      {},
		"ltd":       {},
		"ltd.":      {},
		"llc":       {},
		"corp":      {},
		"corp.":     {},
		"corporation": {},
		"gmbh":      {},
		"s.a.":      {},
		"sa":        {},
		"bv":        {},
		"co":        {},
		"co.":       {},
		"company":   {},
		"srl":       {},
		"ag":        {},
		"plc":       {},
	}

	for len(fields) > 0 {
		last := fields[len(fields)-1]
		if _, ok := suffixes[last]; ok {
			fields = fields[:len(fields)-1]
			continue
		}
		break
	}

	if len(fields) == 0 {
		return s
	}

	return strings.Join(fields, " ")
}

// --- Levenshtein ---

func levenshteinDistance(a, b []rune) int {
	na := len(a)
	nb := len(b)

	if na == 0 {
		return nb
	}
	if nb == 0 {
		return na
	}

	// Ensure a is the shorter.
	if na > nb {
		a, b = b, a
		na, nb = nb, na
	}

	prev := make([]int, na+1)
	curr := make([]int, na+1)

	for i := 0; i <= na; i++ {
		prev[i] = i
	}

	for j := 1; j <= nb; j++ {
		curr[0] = j
		bj := b[j-1]
		for i := 1; i <= na; i++ {
			cost := 0
			if a[i-1] != bj {
				cost = 1
			}
			del := prev[i] + 1
			ins := curr[i-1] + 1
			sub := prev[i-1] + cost

			curr[i] = del
			if ins < curr[i] {
				curr[i] = ins
			}
			if sub < curr[i] {
				curr[i] = sub
			}
		}
		prev, curr = curr, prev
	}

	return prev[na]
}

func levenshteinSimilarity(a, b string) float64 {
	ar := []rune(a)
	br := []rune(b)
	if len(ar) == 0 && len(br) == 0 {
		return 1.0
	}
	dist := levenshteinDistance(ar, br)
	maxLen := len(ar)
	if len(br) > maxLen {
		maxLen = len(br)
	}
	if maxLen == 0 {
		return 1.0
	}
	return 1.0 - float64(dist)/float64(maxLen)
}

// --- token-based metrics ---

func tokenSet(s string) map[string]struct{} {
	m := make(map[string]struct{})
	for _, tok := range strings.Fields(s) {
		if tok == "" {
			continue
		}
		m[tok] = struct{}{}
	}
	return m
}

func jaccardTokens(a, b string) float64 {
	setA := tokenSet(a)
	setB := tokenSet(b)
	if len(setA) == 0 && len(setB) == 0 {
		return 1.0
	}
	if len(setA) == 0 || len(setB) == 0 {
		return 0.0
	}
	inter := 0
	for t := range setA {
		if _, ok := setB[t]; ok {
			inter++
		}
	}
	union := len(setA) + len(setB) - inter
	if union == 0 {
		return 0.0
	}
	return float64(inter) / float64(union)
}

func diceTokens(a, b string) float64 {
	setA := tokenSet(a)
	setB := tokenSet(b)
	if len(setA) == 0 && len(setB) == 0 {
		return 1.0
	}
	if len(setA) == 0 || len(setB) == 0 {
		return 0.0
	}
	inter := 0
	for t := range setA {
		if _, ok := setB[t]; ok {
			inter++
		}
	}
	return (2.0 * float64(inter)) / float64(len(setA)+len(setB))
}

// --- hybrid ---

func hybridSimilarity(a, b string, opts Options) float64 {
	w := opts.Weights
	if w == nil || len(w) == 0 {
		w = map[Metric]float64{
			MetricJaccard:     0.4,
			MetricDice:        0.3,
			MetricLevenshtein: 0.3,
		}
	}

	var sum, total float64

	if weight, ok := w[MetricJaccard]; ok && weight > 0 {
		sum += weight * jaccardTokens(a, b)
		total += weight
	}
	if weight, ok := w[MetricDice]; ok && weight > 0 {
		sum += weight * diceTokens(a, b)
		total += weight
	}
	if weight, ok := w[MetricLevenshtein]; ok && weight > 0 {
		sum += weight * levenshteinSimilarity(a, b)
		total += weight
	}

	if total == 0 {
		return jaccardTokens(a, b)
	}
	return sum / total
}

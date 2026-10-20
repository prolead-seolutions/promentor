// Package vector provides local vector operations, cosine similarity scoring,
// and pgvector-compatible serialization with zero external AI dependencies.
package vector

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

const DefaultVectorDim = 64

// CosineSimilarity computes cosine similarity between two float64 slices in [-1.0, 1.0].
func CosineSimilarity(a, b []float64) float64 {
	if len(a) == 0 || len(b) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, normA, normB float64
	for i := 0; i < len(a); i++ {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

// Tokenize converts text to lowercase alphanumeric tokens.
func Tokenize(text string) []string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	var filtered []string
	stopwords := map[string]bool{
		"a": true, "an": true, "the": true, "and": true, "or": true, "in": true, "on": true,
		"at": true, "to": true, "for": true, "with": true, "of": true, "by": true, "is": true,
		"are": true, "was": true, "were": true, "i": true, "my": true, "you": true, "your": true,
		"it": true, "this": true, "that": true, "have": true, "has": true, "do": true, "does": true,
	}
	for _, w := range words {
		if len(w) > 1 && !stopwords[w] {
			filtered = append(filtered, w)
		}
	}
	return filtered
}

// SimpleEmbedder transforms text into a deterministic dense vector using hashed bag-of-words / n-grams.
func SimpleEmbedder(text string, dim int) []float64 {
	if dim <= 0 {
		dim = DefaultVectorDim
	}
	vec := make([]float64, dim)
	tokens := Tokenize(text)
	if len(tokens) == 0 {
		return vec
	}

	for _, t := range tokens {
		// hash token to bucket
		h := fnv32(t)
		idx := int(h) % dim
		if idx < 0 {
			idx = -idx
		}
		weight := 1.0 + float64(len(t))/10.0
		vec[idx] += weight
	}

	// L2 Normalize
	var norm float64
	for _, v := range vec {
		norm += v * v
	}
	if norm > 0 {
		norm = math.Sqrt(norm)
		for i := range vec {
			vec[i] /= norm
		}
	}
	return vec
}

func fnv32(s string) uint32 {
	var h uint32 = 2166136261
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 16777619
	}
	return h
}

// VectorToString formats float slice into pgvector compatible string "[0.123,0.456,...]".
func VectorToString(vec []float64) string {
	parts := make([]string, len(vec))
	for i, v := range vec {
		parts[i] = fmt.Sprintf("%.6f", v)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

// StringToVector parses pgvector "[0.123,0.456,...]" back into float64 slice.
func StringToVector(s string) []float64 {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	vec := make([]float64, len(parts))
	for i, p := range parts {
		val, _ := strconv.ParseFloat(strings.TrimSpace(p), 64)
		vec[i] = val
	}
	return vec
}

// ScoredText represents a text segment with its vector similarity score.
type ScoredText struct {
	Text  string
	Score float64
	Index int
}

// ExtractTopCentroids splits text into sentences/lines, computes vector centrality, and returns top K key insights.
func ExtractTopCentroids(fullText string, topK int) []string {
	lines := strings.Split(fullText, "\n")
	var chunks []string
	for _, l := range lines {
		trimmed := strings.TrimSpace(l)
		if len(trimmed) > 10 {
			chunks = append(chunks, trimmed)
		}
	}
	if len(chunks) == 0 {
		return nil
	}
	if len(chunks) <= topK {
		return chunks
	}

	docVec := SimpleEmbedder(fullText, DefaultVectorDim)
	var scored []ScoredText
	for i, c := range chunks {
		cVec := SimpleEmbedder(c, DefaultVectorDim)
		sim := CosineSimilarity(docVec, cVec)
		scored = append(scored, ScoredText{
			Text:  c,
			Score: sim,
			Index: i,
		})
	}

	// Sort by highest similarity score
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	// Take topK and restore original chronological order
	selected := scored[:topK]
	sort.Slice(selected, func(i, j int) bool {
		return selected[i].Index < selected[j].Index
	})

	results := make([]string, len(selected))
	for i, s := range selected {
		results[i] = s.Text
	}
	return results
}

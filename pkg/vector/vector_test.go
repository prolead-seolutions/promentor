package vector

import (
	"math"
	"strings"
	"testing"
)

func TestSimpleEmbedder_Length(t *testing.T) {
	vec := SimpleEmbedder("Golang backend distributed systems microservices", DefaultVectorDim)
	if len(vec) != DefaultVectorDim {
		t.Fatalf("expected vector length %d, got %d", DefaultVectorDim, len(vec))
	}
}

func TestSimpleEmbedder_Normalized(t *testing.T) {
	vec := SimpleEmbedder("machine learning neural networks deep learning", DefaultVectorDim)
	var norm float64
	for _, v := range vec {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	if math.Abs(norm-1.0) > 1e-4 {
		t.Errorf("expected L2 norm ~1.0 for non-empty text, got %f", norm)
	}
}

func TestSimpleEmbedder_SimilarTexts(t *testing.T) {
	vec1 := SimpleEmbedder("Golang backend distributed systems microservices", DefaultVectorDim)
	vec2 := SimpleEmbedder("Golang backend systems microservices distributed", DefaultVectorDim)
	sim := CosineSimilarity(vec1, vec2)
	if sim < 0.95 {
		t.Errorf("expected high similarity (>=0.95) for identical bag-of-words, got %f", sim)
	}
}

func TestSimpleEmbedder_DissimilarTexts(t *testing.T) {
	vec1 := SimpleEmbedder("Golang backend distributed systems microservices database", DefaultVectorDim)
	vec3 := SimpleEmbedder("cooking recipe pasta tomato sauce italian cuisine", DefaultVectorDim)
	sim := CosineSimilarity(vec1, vec3)
	if sim > 0.5 {
		t.Errorf("expected lower similarity (<0.5) between disparate domains, got %f", sim)
	}
}

func TestSimpleEmbedder_EmptyText(t *testing.T) {
	vec := SimpleEmbedder("", DefaultVectorDim)
	for _, v := range vec {
		if v != 0 {
			t.Errorf("expected zero vector for empty text, got non-zero entry")
			break
		}
	}
}

func TestCosineSimilarity_Identical(t *testing.T) {
	a := []float64{1, 0, 0, 0}
	sim := CosineSimilarity(a, a)
	if math.Abs(sim-1.0) > 1e-9 {
		t.Errorf("identical vectors should have similarity 1.0, got %f", sim)
	}
}

func TestCosineSimilarity_Orthogonal(t *testing.T) {
	a := []float64{1, 0, 0}
	b := []float64{0, 1, 0}
	sim := CosineSimilarity(a, b)
	if math.Abs(sim) > 1e-9 {
		t.Errorf("orthogonal vectors should have similarity 0, got %f", sim)
	}
}

func TestCosineSimilarity_LengthMismatch(t *testing.T) {
	a := []float64{1, 2}
	b := []float64{1, 2, 3}
	sim := CosineSimilarity(a, b)
	if sim != 0 {
		t.Errorf("mismatched lengths should return 0, got %f", sim)
	}
}

func TestVectorRoundTrip(t *testing.T) {
	v := []float64{0.1, -0.5, 0.888}
	s := VectorToString(v)
	if !strings.HasPrefix(s, "[") || !strings.HasSuffix(s, "]") {
		t.Errorf("expected bracket-enclosed string, got: %s", s)
	}
	// Round-trip: parse back
	parsed := StringToVector(s)
	if len(parsed) != 3 {
		t.Fatalf("expected parsed length 3, got %d", len(parsed))
	}
	if math.Abs(parsed[0]-0.1) > 1e-4 {
		t.Errorf("first element mismatch: %f", parsed[0])
	}
	if math.Abs(parsed[1]-(-0.5)) > 1e-4 {
		t.Errorf("second element mismatch: %f", parsed[1])
	}
	if math.Abs(parsed[2]-0.888) > 1e-4 {
		t.Errorf("third element mismatch: %f", parsed[2])
	}
}

func TestStringToVector_Empty(t *testing.T) {
	v := StringToVector("")
	if v != nil {
		t.Errorf("expected nil for empty string, got %v", v)
	}
}

func TestExtractTopCentroids_MultiLine(t *testing.T) {
	text := "golang backend distributed systems\nmachine learning neural networks\nkubernetes container orchestration cloud\npython data science analytics"
	centroids := ExtractTopCentroids(text, 2)
	if len(centroids) != 2 {
		t.Fatalf("expected 2 centroids, got %d", len(centroids))
	}
}

func TestExtractTopCentroids_FewerThanK(t *testing.T) {
	text := "only one meaningful line here with enough chars"
	centroids := ExtractTopCentroids(text, 5)
	if len(centroids) > 5 {
		t.Errorf("expected at most 5 centroids, got %d", len(centroids))
	}
}

func TestTokenize(t *testing.T) {
	tokens := Tokenize("The quick brown fox and the lazy dog.")
	// "the" and "and" are stopwords and should be filtered
	for _, tok := range tokens {
		if tok == "the" || tok == "and" {
			t.Errorf("stopword '%s' should be filtered out", tok)
		}
	}
	if len(tokens) == 0 {
		t.Error("expected non-empty tokens")
	}
}

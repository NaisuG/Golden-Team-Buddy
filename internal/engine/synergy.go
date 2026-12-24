package engine

import (
	"math"

	"github.com/NaisuG/Golden-Team-Buddy/internal/catalog"
)

// Vector is a champion described by its traits: 1 for each trait it has.
//
// These vectors are built by hand from the trait list (multi-hot encoding). They
// are not learned embeddings: no model or training data is involved.
type Vector map[string]float64

func ChampionVector(c *catalog.Catalog, championKey string) Vector {
	traits := c.TraitsOf(championKey)
	v := make(Vector, len(traits))
	for _, t := range traits {
		v[t.Key] = 1
	}
	return v
}

// Synergy is the cosine similarity between the traits of two champions: 0 when
// they share none, 1 when they have exactly the same ones.
//
// Algorithm: cosine is used instead of counting shared traits because it takes
// into account how many traits each champion has. Sharing one trait out of one
// is a closer match than sharing one out of three.
func Synergy(a, b Vector) float64 {
	var dot, magA, magB float64
	for key, va := range a {
		magA += va * va
		if vb, ok := b[key]; ok {
			dot += va * vb
		}
	}
	for _, vb := range b {
		magB += vb * vb
	}
	if magA == 0 || magB == 0 {
		return 0
	}
	return dot / (math.Sqrt(magA) * math.Sqrt(magB))
}

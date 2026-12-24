package catalog

import (
	"embed"
	"encoding/json"
	"fmt"
	"sort"
)

type championsFile struct {
	Set       int        `json:"set"`
	Patch     string     `json:"patch"`
	Champions []Champion `json:"champions"`
}

type traitsFile struct {
	Traits []Trait `json:"traits"`
}

func loadFromBytes(champData, traitData []byte) (*Catalog, error) {
	c := New()

	var cf championsFile
	if err := json.Unmarshal(champData, &cf); err != nil {
		return nil, err
	}
	c.Set = cf.Set
	c.Patch = cf.Patch
	for _, champ := range cf.Champions {
		c.Champions[champ.Key] = champ
	}

	var tf traitsFile
	if err := json.Unmarshal(traitData, &tf); err != nil {
		return nil, err
	}
	for _, trait := range tf.Traits {
		c.Traits[trait.Key] = trait
	}

	return c, nil
}

// Validate checks that the catalog is consistent: valid costs, traits that
// exist, and breakpoints sorted from lowest to highest, which the engine's
// scoring relies on. It returns every problem found, sorted.
func (c *Catalog) Validate() []error {
	var problems []string
	for key, champ := range c.Champions {
		validCost := (champ.Cost >= 1 && champ.Cost <= 5) || champ.Cost == 7
		if !validCost {
			problems = append(problems, fmt.Sprintf("%s: invalid cost %d (want 1 to 5, or 7)", key, champ.Cost))
		}
		if len(champ.Traits) == 0 {
			problems = append(problems, fmt.Sprintf("%s: no traits", key))
		}
		for _, t := range champ.Traits {
			if _, ok := c.Traits[t]; !ok {
				problems = append(problems, fmt.Sprintf("%s: unknown trait %q", key, t))
			}
		}
	}
	for key, trait := range c.Traits {
		if len(trait.Breakpoints) == 0 {
			problems = append(problems, fmt.Sprintf("trait %s: no breakpoints", key))
		}
		for i := 1; i < len(trait.Breakpoints); i++ {
			if trait.Breakpoints[i].Min <= trait.Breakpoints[i-1].Min {
				problems = append(problems, fmt.Sprintf("trait %s: breakpoints out of order", key))
				break
			}
		}
	}
	sort.Strings(problems)

	errs := make([]error, len(problems))
	for i, p := range problems {
		errs[i] = fmt.Errorf("%s", p)
	}
	return errs
}

//go:embed data/champions.json data/traits.json
var embeddedData embed.FS

// LoadEmbedded loads the catalog compiled into the binary from data/.
func LoadEmbedded() (*Catalog, error) {
	champData, err := embeddedData.ReadFile("data/champions.json")
	if err != nil {
		return nil, err
	}
	traitData, err := embeddedData.ReadFile("data/traits.json")
	if err != nil {
		return nil, err
	}
	return loadFromBytes(champData, traitData)
}

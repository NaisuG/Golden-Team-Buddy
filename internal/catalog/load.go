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

// Validate revisa que el catálogo sea coherente: costos válidos, traits
// que existen, y breakpoints ordenados de menor a mayor (el puntaje del
// motor depende de ese orden). Devuelve todos los problemas, ordenados.
func (c *Catalog) Validate() []error {
	var problems []string
	for key, champ := range c.Champions {
		validCost := (champ.Cost >= 1 && champ.Cost <= 5) || (champ.Cost == 7 && champ.Unlockable)
		if !validCost {
			problems = append(problems, fmt.Sprintf("%s: costo %d inválido (1 a 5, o 7 si es desbloqueable)", key, champ.Cost))
		}
		if len(champ.Traits) == 0 {
			problems = append(problems, fmt.Sprintf("%s: no tiene traits", key))
		}
		for _, t := range champ.Traits {
			if _, ok := c.Traits[t]; !ok {
				problems = append(problems, fmt.Sprintf("%s: trait desconocido %q", key, t))
			}
		}
	}
	for key, trait := range c.Traits {
		if len(trait.Breakpoints) == 0 {
			problems = append(problems, fmt.Sprintf("trait %s: sin breakpoints", key))
		}
		for i := 1; i < len(trait.Breakpoints); i++ {
			if trait.Breakpoints[i].Min <= trait.Breakpoints[i-1].Min {
				problems = append(problems, fmt.Sprintf("trait %s: breakpoints desordenados", key))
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

// LoadEmbedded carga el catálogo incluido en el binario desde data/.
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

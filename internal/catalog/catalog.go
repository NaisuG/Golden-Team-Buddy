package catalog

type Breakpoint struct {
	Style string `json:"style"`
	Min   int    `json:"min"`
}

// Trait is a set trait with its breakpoints, sorted from lowest to highest.
type Trait struct {
	Key         string       `json:"key"`
	Name        string       `json:"name"`
	Breakpoints []Breakpoint `json:"styles"`
	ImageURL    string       `json:"imageUrl,omitempty"`
}

// Champion is a champion of the set. Cost is its shop cost: 1 to 5, or 7 for the
// special ones. Key and Name differ (two champions are called Akali), so all
// logic uses Key and Name is only for display.
type Champion struct {
	Key      string   `json:"key"`
	Name     string   `json:"name"`
	Cost     int      `json:"cost"`
	Traits   []string `json:"traits"`
	ImageURL string   `json:"imageUrl,omitempty"`
}

// Catalog holds the champions and traits of a set, indexed by key.
// Set and Patch tell which TFT set and patch the data belongs to.
type Catalog struct {
	Set       int
	Patch     string
	Champions map[string]Champion
	Traits    map[string]Trait
}

func New() *Catalog {
	return &Catalog{
		Champions: make(map[string]Champion),
		Traits:    make(map[string]Trait),
	}
}

func (c *Catalog) TraitsOf(championKey string) []Trait {
	champ, ok := c.Champions[championKey]
	if !ok {
		return nil
	}
	traits := make([]Trait, 0, len(champ.Traits))
	for _, key := range champ.Traits {
		if t, ok := c.Traits[key]; ok {
			traits = append(traits, t)
		}
	}
	return traits
}

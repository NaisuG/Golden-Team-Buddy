package catalog

import "testing"

func TestLoadFromBytes(t *testing.T) {
	champJSON := `{"season":"set17","champions":[{"key":"Illaoi","name":"Illaoi","cost":3,"traits":["Anima","Shepherd","Vanguard"]}]}`

	traitJSON := `{"season":"set17","traits":[{"key":"Anima","name":"Anima","styles":[{"style":"bronze","min":3},{"style":"gold","min":5}]}]}`

	c, err := loadFromBytes([]byte(champJSON), []byte(traitJSON))
	if err != nil {
		t.Fatalf("loadFromBytes() error = %v", err)
	}

	illaoi, ok := c.Champions["Illaoi"]
	if !ok {
		t.Fatal("Illaoi was not loaded")
	}
	if illaoi.Cost != 3 {
		t.Errorf("Illaoi.Cost = %d, want 3", illaoi.Cost)
	}

	anima, ok := c.Traits["Anima"]
	if !ok {
		t.Fatal("Anima was not loaded")
	}
	if len(anima.Breakpoints) != 2 {
		t.Fatalf("Anima has %d breakpoints, want 2", len(anima.Breakpoints))
	}
	if anima.Breakpoints[1].Min != 5 {
		t.Errorf("second Anima breakpoint: Min = %d, want 5", anima.Breakpoints[1].Min)
	}
}

func TestLoadFromBytesReadsSetAndPatch(t *testing.T) {
	champJSON := `{"set":19,"patch":"16.24.1","champions":[{"key":"TFT19_Ahri","name":"Ahri","cost":2,"traits":["TFT19_Mage"],"imageUrl":"https://example.com/ahri.png"}]}`
	traitJSON := `{"set":19,"patch":"16.24.1","traits":[{"key":"TFT19_Mage","name":"Mage","styles":[{"style":"bronze","min":2}]}]}`

	c, err := loadFromBytes([]byte(champJSON), []byte(traitJSON))
	if err != nil {
		t.Fatalf("loadFromBytes() error = %v", err)
	}
	if c.Set != 19 || c.Patch != "16.24.1" {
		t.Errorf("Set/Patch = %d/%q, want 19/16.24.1", c.Set, c.Patch)
	}
	if got := c.Champions["TFT19_Ahri"].ImageURL; got != "https://example.com/ahri.png" {
		t.Errorf("ImageURL = %q", got)
	}
}

func TestValidateFindsProblems(t *testing.T) {
	c := New()
	c.Traits["Good"] = Trait{Key: "Good", Breakpoints: []Breakpoint{{Min: 2}, {Min: 4}}}
	c.Traits["Unsorted"] = Trait{Key: "Unsorted", Breakpoints: []Breakpoint{{Min: 4}, {Min: 2}}}
	c.Champions["Ok"] = Champion{Key: "Ok", Cost: 1, Traits: []string{"Good"}}
	c.Champions["BadCost"] = Champion{Key: "BadCost", Cost: 6, Traits: []string{"Good"}}
	c.Champions["Special"] = Champion{Key: "Special", Cost: 7, Traits: []string{"Good"}}
	c.Champions["Ghost"] = Champion{Key: "Ghost", Cost: 2, Traits: []string{"Missing"}}

	errs := c.Validate()
	if len(errs) != 3 {
		t.Fatalf("Validate() found %d problems, want 3: %v", len(errs), errs)
	}
}

// The embedded catalog ships inside the binary, so this test stops in CI any
// broken data that got past the ETL.
func TestEmbeddedCatalogIsValid(t *testing.T) {
	c, err := LoadEmbedded()
	if err != nil {
		t.Fatalf("LoadEmbedded() error = %v", err)
	}
	for _, e := range c.Validate() {
		t.Error(e)
	}
}

func TestLoadEmbedded(t *testing.T) {
	c, err := LoadEmbedded()
	if err != nil {
		t.Fatalf("LoadEmbedded() error = %v", err)
	}
	if len(c.Champions) == 0 {
		t.Error("LoadEmbedded() loaded no champions")
	}
	if len(c.Traits) == 0 {
		t.Error("LoadEmbedded() loaded no traits")
	}
}

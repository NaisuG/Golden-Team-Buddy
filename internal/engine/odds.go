package engine

// PoolSize is how many copies of each champion the shared pool holds, by cost.
var PoolSize = map[int]int{
	1: 30,
	2: 25,
	3: 18,
	4: 10,
	5: 9,
}

// ShopOddsByLevel is the chance of a shop slot showing each cost, by level (Set 19).
var ShopOddsByLevel = map[int]map[int]float64{
	1:  {1: 1.00, 2: 0.00, 3: 0.00, 4: 0.00, 5: 0.00},
	2:  {1: 1.00, 2: 0.00, 3: 0.00, 4: 0.00, 5: 0.00},
	3:  {1: 0.75, 2: 0.25, 3: 0.00, 4: 0.00, 5: 0.00},
	4:  {1: 0.55, 2: 0.30, 3: 0.15, 4: 0.00, 5: 0.00},
	5:  {1: 0.45, 2: 0.33, 3: 0.20, 4: 0.02, 5: 0.00},
	6:  {1: 0.30, 2: 0.40, 3: 0.25, 4: 0.05, 5: 0.00},
	7:  {1: 0.16, 2: 0.30, 3: 0.43, 4: 0.10, 5: 0.01},
	8:  {1: 0.15, 2: 0.20, 3: 0.32, 4: 0.30, 5: 0.03},
	9:  {1: 0.10, 2: 0.17, 3: 0.25, 4: 0.33, 5: 0.15},
	10: {1: 0.05, 2: 0.10, 3: 0.20, 4: 0.40, 5: 0.25},
}

// OddsOf returns the shop odds of a cost at a level, and false if unknown.
//
// Champions that cost 7 have no odds of their own: they show up in the 5-cost slot.
func OddsOf(level, cost int) (float64, bool) {
	if cost == 7 {
		cost = 5
	}
	byCost, ok := ShopOddsByLevel[level]
	if !ok {
		return 0, false
	}
	p, ok := byCost[cost]
	if !ok {
		return 0, false
	}
	return p, true
}

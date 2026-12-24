export namespace catalog {
	
	export class Champion {
	    key: string;
	    name: string;
	    cost: number;
	    traits: string[];
	    imageUrl?: string;
	
	    static createFrom(source: any = {}) {
	        return new Champion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.cost = source["cost"];
	        this.traits = source["traits"];
	        this.imageUrl = source["imageUrl"];
	    }
	}

}

export namespace engine {
	
	export class ActiveTrait {
	    Name: string;
	    Count: number;
	    Style: string;
	
	    static createFrom(source: any = {}) {
	        return new ActiveTrait(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Name = source["Name"];
	        this.Count = source["Count"];
	        this.Style = source["Style"];
	    }
	}
	export class CostOdds {
	    Cost: number;
	    Odds: number;
	    Suggested: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CostOdds(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Cost = source["Cost"];
	        this.Odds = source["Odds"];
	        this.Suggested = source["Suggested"];
	    }
	}
	export class Score {
	    Strength: number;
	    Kept: number;
	    Synergy: number;
	
	    static createFrom(source: any = {}) {
	        return new Score(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Strength = source["Strength"];
	        this.Kept = source["Kept"];
	        this.Synergy = source["Synergy"];
	    }
	}
	export class TraitProgress {
	    Key: string;
	    Name: string;
	    ImageURL: string;
	    Count: number;
	    Style: string;
	    Breakpoints: number[];
	
	    static createFrom(source: any = {}) {
	        return new TraitProgress(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Key = source["Key"];
	        this.Name = source["Name"];
	        this.ImageURL = source["ImageURL"];
	        this.Count = source["Count"];
	        this.Style = source["Style"];
	        this.Breakpoints = source["Breakpoints"];
	    }
	}
	export class Summary {
	    Level: number;
	    Traits: TraitProgress[];
	    ShopOdds: CostOdds[];
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Level = source["Level"];
	        this.Traits = this.convertValues(source["Traits"], TraitProgress);
	        this.ShopOdds = this.convertValues(source["ShopOdds"], CostOdds);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Variant {
	    Champions: string[];
	    Added: string[];
	    Removed: string[];
	    Traits: ActiveTrait[];
	    Pivot: boolean;
	    Score: Score;
	    Children: Variant[];
	
	    static createFrom(source: any = {}) {
	        return new Variant(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Champions = source["Champions"];
	        this.Added = source["Added"];
	        this.Removed = source["Removed"];
	        this.Traits = this.convertValues(source["Traits"], ActiveTrait);
	        this.Pivot = source["Pivot"];
	        this.Score = this.convertValues(source["Score"], Score);
	        this.Children = this.convertValues(source["Children"], Variant);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace main {
	
	export class CatalogInfo {
	    set: number;
	    patch: string;
	
	    static createFrom(source: any = {}) {
	        return new CatalogInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.set = source["set"];
	        this.patch = source["patch"];
	    }
	}

}


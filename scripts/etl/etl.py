"""Builds the TFT data that GTB uses.

Sources:
- Data Dragon (official, from Riot): which champions are in the set, their cost
  and images, and which traits exist.
- scripts/etl/set<N>.json (in this repo): the traits of each champion and the
  trait breakpoints. Data Dragon does not publish them, and CommunityDragon has
  no data since Set 19, when TFT moved to its own client. It is reviewed by hand
  on every set, or patch that changes traits.

Output: internal/catalog/data/champions.json and traits.json, in the format that
internal/catalog reads. If the sources disagree (a missing or extra champion, a
trait that does not exist, an unknown color) the script stops without writing
anything, so that broken data never gets embedded in the binary.
"""

import argparse
import json
import sys
import urllib.request
from pathlib import Path

DEFAULT_SET = 19
DEFAULT_LANGUAGE = "en_US"

DDRAGON_VERSIONS = "https://ddragon.leagueoflegends.com/api/versions.json"
DDRAGON_DATA = "https://ddragon.leagueoflegends.com/cdn/{version}/data/{language}/{dataset}.json"
DDRAGON_IMAGE = "https://ddragon.leagueoflegends.com/cdn/{version}/img/{group}/{file}"

STYLES = {"bronze", "silver", "gold", "chromatic", "unique"}
COSTS = {1, 2, 3, 4, 5, 7}

SCRIPT_DIR = Path(__file__).resolve().parent
RAW_DIR = SCRIPT_DIR / "raw"
OUTPUT_DIR = SCRIPT_DIR.parent.parent / "internal" / "catalog" / "data"


class DataError(Exception):
    """The sources disagree with each other; the data must not be written."""


def fetch_json(url):
    request = urllib.request.Request(url, headers={"User-Agent": "golden-team-buddy-etl"})
    with urllib.request.urlopen(request, timeout=60) as response:
        return json.load(response)


def read_json(path):
    with open(path, "r", encoding="utf-8") as f:
        return json.load(f)


def write_json(path, data):
    with open(path, "w", encoding="utf-8", newline="\n") as f:
        json.dump(data, f, indent=2, ensure_ascii=False)
        f.write("\n")


def download(version, language):
    RAW_DIR.mkdir(parents=True, exist_ok=True)
    for name, dataset in (("ddragon_champions", "tft-champion"), ("ddragon_traits", "tft-trait")):
        url = DDRAGON_DATA.format(version=version, language=language, dataset=dataset)
        print(f"downloading {url}")
        write_json(RAW_DIR / f"{name}.json", fetch_json(url))
    write_json(RAW_DIR / "meta.json", {"ddragonVersion": version, "language": language})


def image_url(version, image, field):
    """URL of a Data Dragon image, or None if the file name is empty."""
    if not image or not image.get(field) or not image.get("group"):
        return None
    return DDRAGON_IMAGE.format(version=version, group=image["group"], file=image[field])


def check_styles(key, styles):
    errors = []
    if not styles:
        errors.append(f"trait {key}: no breakpoints")
    for bp in styles:
        if bp["style"] not in STYLES:
            errors.append(f"trait {key}: unknown color {bp['style']!r}")
    mins = [bp["min"] for bp in styles]
    if any(b <= a for a, b in zip(mins, mins[1:])):
        errors.append(f"trait {key}: breakpoints out of order or repeated {mins}")
    return errors


def build_catalog(ddragon_champions, ddragon_traits, curated, version):
    dd_champions = {c["id"]: c for c in ddragon_champions["data"].values()}
    dd_traits = {t["id"]: t for t in ddragon_traits["data"].values()}
    cur_champions, cur_traits = curated["champions"], curated["traits"]
    source = f"set{curated['set']}.json"

    errors = []
    for key in sorted(set(dd_champions) - set(cur_champions)):
        errors.append(f"{key} ({dd_champions[key]['name']}) is in Data Dragon but missing in {source}")
    for key in sorted(set(cur_champions) - set(dd_champions)):
        errors.append(f"{key} ({cur_champions[key]['name']}) is in {source} but not in Data Dragon")

    champions, used_traits = [], set()
    for key in sorted(set(dd_champions) & set(cur_champions)):
        dd, cur = dd_champions[key], cur_champions[key]
        if not cur["traits"]:
            errors.append(f"{key} ({cur['name']}) has no traits")
        for trait in cur["traits"]:
            if trait not in cur_traits:
                errors.append(f"{key}: trait {trait!r} is not defined in {source}")
        used_traits.update(cur["traits"])
        if dd["cost"] not in COSTS:
            errors.append(f"{key} ({cur['name']}) has an unexpected cost: {dd['cost']}")

        champions.append({
            "key": key,
            "name": cur["name"],
            "cost": dd["cost"],
            "traits": cur["traits"],
            "imageUrl": image_url(version, dd.get("image"), "icon"),
        })

    traits = []
    for key in sorted(cur_traits):
        cur = cur_traits[key]
        if key not in dd_traits:
            errors.append(f"trait {key} ({cur['name']}) is in {source} but not in Data Dragon")
        if key not in used_traits:
            errors.append(f"trait {key} ({cur['name']}) is not used by any champion")
        errors.extend(check_styles(key, cur["styles"]))
        traits.append({
            "key": key,
            "name": cur["name"],
            "styles": cur["styles"],
            "imageUrl": image_url(version, dd_traits.get(key, {}).get("image"), "full"),
        })

    if errors:
        raise DataError("\n".join(errors))
    return champions, traits


def report(champions, traits):
    print(f"\n{len(champions)} champions, {len(traits)} traits")
    by_cost = {}
    for c in champions:
        by_cost[c["cost"]] = by_cost.get(c["cost"], 0) + 1
    print("by cost: " + ", ".join(f"{cost}: {n}" for cost, n in sorted(by_cost.items())))
    print("\ntraits (check the breakpoints against the game):")
    for t in sorted(traits, key=lambda t: t["name"]):
        steps = " / ".join(f"{bp['min']} {bp['style']}" for bp in t["styles"])
        print(f"  {t['name']:<20} {steps}")


def main(argv=None):
    parser = argparse.ArgumentParser(description="Builds the TFT data for GTB.")
    parser.add_argument("--set", type=int, default=DEFAULT_SET, help=f"set number (default {DEFAULT_SET})")
    parser.add_argument("--language", default=DEFAULT_LANGUAGE, help="Data Dragon language, e.g. en_US or es_MX")
    parser.add_argument("--version", help="Data Dragon version (default: latest)")
    parser.add_argument("--offline", action="store_true", help="use the files in scripts/etl/raw/ without downloading")
    args = parser.parse_args(argv)

    curated_path = SCRIPT_DIR / f"set{args.set}.json"
    if not curated_path.exists():
        print(f"{curated_path} not found: write the traits and breakpoints of set {args.set}", file=sys.stderr)
        return 1

    if not args.offline:
        download(args.version or fetch_json(DDRAGON_VERSIONS)[0], args.language)

    curated = read_json(curated_path)
    version = read_json(RAW_DIR / "meta.json")["ddragonVersion"]
    try:
        champions, traits = build_catalog(
            read_json(RAW_DIR / "ddragon_champions.json"),
            read_json(RAW_DIR / "ddragon_traits.json"),
            curated,
            version,
        )
    except DataError as e:
        print(f"the sources disagree, nothing was written:\n{e}", file=sys.stderr)
        return 1

    header = {"set": curated["set"], "patch": curated["patch"], "dataDragon": version}
    OUTPUT_DIR.mkdir(parents=True, exist_ok=True)
    write_json(OUTPUT_DIR / "champions.json", {**header, "champions": champions})
    write_json(OUTPUT_DIR / "traits.json", {**header, "traits": traits})
    report(champions, traits)
    return 0


if __name__ == "__main__":
    sys.exit(main())

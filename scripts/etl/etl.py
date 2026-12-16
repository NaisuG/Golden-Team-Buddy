"""Descarga y limpia los datos de TFT que usa GTB.

Fuentes:
- Data Dragon (oficial de Riot): qué campeones salen en la tienda del set,
  con su nombre, costo e imagen.
- CommunityDragon (extraída de los archivos del juego): los traits de cada
  campeón y los breakpoints de cada trait, que Data Dragon no incluye.

Salida: internal/catalog/data/champions.json y traits.json, con el mismo
formato que lee internal/catalog. El script se detiene con error si las dos
fuentes no cuadran (un campeón de la tienda que CommunityDragon no conoce, un
trait que no existe, un color de breakpoint desconocido), para no embeber
datos rotos en el binario.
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
CDRAGON_TFT = "https://raw.communitydragon.org/{patch}/cdragon/tft/{language}.json"

# Color de cada breakpoint según el número "style" de CommunityDragon. Un
# número que no esté acá detiene el ETL: mejor fallar que adivinar.
STYLE_NAMES = {
    1: "bronze",
    3: "silver",
    4: "unique",
    5: "gold",
    6: "chromatic",
}

# CommunityDragon usa un maxUnits enorme para el último breakpoint (sin tope).
OPEN_ENDED_MAX = 25

SCRIPT_DIR = Path(__file__).resolve().parent
RAW_DIR = SCRIPT_DIR / "raw"
OUTPUT_DIR = SCRIPT_DIR.parent.parent / "internal" / "catalog" / "data"


class DataError(Exception):
    """Las fuentes no cuadran entre sí; los datos no se deben escribir."""


def fetch_json(url):
    request = urllib.request.Request(url, headers={"User-Agent": "golden-team-buddy-etl"})
    with urllib.request.urlopen(request, timeout=60) as response:
        return json.load(response)


def read_json(path):
    with open(path, "r", encoding="utf-8") as f:
        return json.load(f)


def write_json(path, data):
    with open(path, "w", encoding="utf-8") as f:
        json.dump(data, f, indent=2, ensure_ascii=False)
        f.write("\n")


def cdragon_patch(ddragon_version):
    """16.24.1 -> 16.24 (CommunityDragon publica por major.minor)."""
    major, minor = ddragon_version.split(".")[:2]
    return f"{major}.{minor}"


def download(version, language, patch):
    RAW_DIR.mkdir(parents=True, exist_ok=True)
    sources = {
        "ddragon_champions": DDRAGON_DATA.format(version=version, language=language, dataset="tft-champion"),
        "ddragon_traits": DDRAGON_DATA.format(version=version, language=language, dataset="tft-trait"),
        "cdragon": CDRAGON_TFT.format(patch=patch, language=language.lower()),
    }
    for name, url in sources.items():
        print(f"descargando {url}")
        write_json(RAW_DIR / f"{name}.json", fetch_json(url))
    write_json(RAW_DIR / "meta.json", {"ddragonVersion": version, "cdragonPatch": patch, "language": language})


def ddragon_image(version, image):
    if not image or not image.get("full") or not image.get("group"):
        return None
    return DDRAGON_IMAGE.format(version=version, group=image["group"], file=image["full"])


def shop_champions(ddragon, set_number):
    """Campeones de la tienda del set, según Data Dragon.

    Las claves de tft-champion.json son rutas tipo
    "Maps/Shipping/Map22/Sets/TFTSet19/Shop/TFT19_Ahri"; el tramo "/Shop/"
    es lo que separa a los campeones comprables de invocaciones y unidades
    de modos especiales.
    """
    marker = f"/Sets/TFTSet{set_number}/Shop/"
    prefix = f"TFT{set_number}_"
    champions = {}
    for path, entry in ddragon["data"].items():
        in_set = marker in path or (path.startswith(prefix) and "/" not in path)
        if not in_set:
            continue
        cost = entry.get("cost", entry.get("tier"))
        champions[entry["id"]] = {"name": entry["name"], "cost": cost, "image": entry.get("image")}
    return champions


def cdragon_set(cdragon, set_number):
    """El bloque del set en CommunityDragon.

    setData trae a veces varias entradas por set (modos de juego); la del
    modo normal tiene el mutator "TFTSet<n>". Si no está, se usa sets[n].
    """
    mutator = f"TFTSet{set_number}"
    for entry in cdragon.get("setData", []):
        if entry.get("mutator") == mutator:
            return entry
    by_number = cdragon.get("sets", {}).get(str(set_number))
    if by_number:
        return by_number
    raise DataError(f"CommunityDragon no tiene el set {set_number} (mutator {mutator})")


def clean_trait(raw):
    breakpoints = []
    for effect in raw.get("effects", []):
        style = effect.get("style")
        if style not in STYLE_NAMES:
            raise DataError(f"trait {raw['apiName']}: style desconocido {style!r}")
        max_units = effect.get("maxUnits")
        breakpoints.append({
            "style": STYLE_NAMES[style],
            "min": effect["minUnits"],
            "max": max_units if max_units is not None and max_units < OPEN_ENDED_MAX else None,
        })
    breakpoints.sort(key=lambda bp: bp["min"])
    if not breakpoints:
        raise DataError(f"trait {raw['apiName']} no tiene breakpoints")
    return {"key": raw["apiName"], "name": raw["name"], "styles": breakpoints}


def build_catalog(ddragon_champions, ddragon_traits, cdragon, set_number, version):
    shop = shop_champions(ddragon_champions, set_number)
    if not shop:
        raise DataError(f"Data Dragon no tiene campeones de tienda para el set {set_number}")

    tft_set = cdragon_set(cdragon, set_number)
    cd_champions = {c["apiName"]: c for c in tft_set["champions"]}

    # Los campeones de CommunityDragon nombran sus traits por nombre visible,
    # no por apiName, así que se arma el puente nombre -> trait.
    traits_by_name = {}
    duplicated = set()
    for raw in tft_set["traits"]:
        if raw["name"] in traits_by_name:
            duplicated.add(raw["name"])
        traits_by_name[raw["name"]] = raw

    ddragon_trait_images = {
        entry["id"]: ddragon_image(version, entry.get("image"))
        for entry in ddragon_traits.get("data", {}).values()
    }

    errors, warnings = [], []
    champions, used_traits = [], {}
    for key in sorted(shop):
        dd = shop[key]
        cd = cd_champions.get(key)
        if cd is None:
            errors.append(f"{key} ({dd['name']}) está en la tienda de Data Dragon pero no en CommunityDragon")
            continue
        if cd.get("cost") != dd["cost"]:
            warnings.append(f"{key}: costo {dd['cost']} en Data Dragon y {cd.get('cost')} en CommunityDragon; se usa Data Dragon")

        trait_keys = []
        for trait_name in cd.get("traits", []):
            if trait_name in duplicated:
                errors.append(f"{key}: el trait '{trait_name}' tiene más de una definición en CommunityDragon")
                continue
            raw = traits_by_name.get(trait_name)
            if raw is None:
                errors.append(f"{key}: trait '{trait_name}' no existe en CommunityDragon")
                continue
            trait_keys.append(raw["apiName"])
            used_traits[raw["apiName"]] = raw

        if not trait_keys:
            errors.append(f"{key} ({dd['name']}) no tiene traits")
        if dd["cost"] not in (1, 2, 3, 4, 5):
            errors.append(f"{key} ({dd['name']}) tiene costo {dd['cost']}, se esperaba 1 a 5")

        champions.append({
            "key": key,
            "name": dd["name"],
            "cost": dd["cost"],
            "traits": trait_keys,
            "imageUrl": ddragon_image(version, dd.get("image")),
        })

    traits = []
    for key in sorted(used_traits):
        try:
            trait = clean_trait(used_traits[key])
        except DataError as e:
            errors.append(str(e))
            continue
        trait["imageUrl"] = ddragon_trait_images.get(key)
        traits.append(trait)

    if errors:
        raise DataError("\n".join(errors))
    return champions, traits, warnings


def report(champions, traits, warnings):
    print(f"\n{len(champions)} campeones, {len(traits)} traits")
    by_cost = {}
    for c in champions:
        by_cost[c["cost"]] = by_cost.get(c["cost"], 0) + 1
    print("por costo: " + ", ".join(f"{cost}: {n}" for cost, n in sorted(by_cost.items())))
    print("\ntraits (revisa los breakpoints contra el juego):")
    for t in traits:
        steps = " / ".join(f"{bp['min']} {bp['style']}" for bp in t["styles"])
        print(f"  {t['name']:<24} {steps}")
    for w in warnings:
        print(f"aviso: {w}")


def main(argv=None):
    parser = argparse.ArgumentParser(description="Descarga y limpia los datos de TFT para GTB.")
    parser.add_argument("--set", type=int, default=DEFAULT_SET, help=f"número de set (default {DEFAULT_SET})")
    parser.add_argument("--language", default=DEFAULT_LANGUAGE, help="idioma de Data Dragon, ej. en_US o es_MX")
    parser.add_argument("--version", help="versión de Data Dragon (default: la más reciente)")
    parser.add_argument("--offline", action="store_true", help="usa los archivos de scripts/etl/raw/ sin descargar")
    args = parser.parse_args(argv)

    if not args.offline:
        version = args.version or fetch_json(DDRAGON_VERSIONS)[0]
        download(version, args.language, cdragon_patch(version))

    meta = read_json(RAW_DIR / "meta.json")
    try:
        champions, traits, warnings = build_catalog(
            read_json(RAW_DIR / "ddragon_champions.json"),
            read_json(RAW_DIR / "ddragon_traits.json"),
            read_json(RAW_DIR / "cdragon.json"),
            args.set,
            meta["ddragonVersion"],
        )
    except DataError as e:
        print(f"los datos no cuadran, no se escribió nada:\n{e}", file=sys.stderr)
        return 1

    header = {"set": args.set, "patch": meta["ddragonVersion"]}
    OUTPUT_DIR.mkdir(parents=True, exist_ok=True)
    write_json(OUTPUT_DIR / "champions.json", {**header, "champions": champions})
    write_json(OUTPUT_DIR / "traits.json", {**header, "traits": traits})
    report(champions, traits, warnings)
    return 0


if __name__ == "__main__":
    sys.exit(main())

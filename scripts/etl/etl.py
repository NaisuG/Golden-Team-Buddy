"""Genera los datos de TFT que usa GTB.

Fuentes:
- Data Dragon (oficial de Riot): qué campeones tiene el set, con su costo e
  imagen, y qué traits existen.
- scripts/etl/set<N>.json (en este repo): los traits de cada campeón, los
  breakpoints y qué campeones hay que desbloquear. Data Dragon no lo publica, y
  CommunityDragon no tiene datos desde el Set 19, cuando TFT pasó a su propio
  cliente. Se revisa a mano en cada set o parche que cambie traits.

Salida: internal/catalog/data/champions.json y traits.json, con el formato que
lee internal/catalog. El script se detiene sin escribir nada si las dos fuentes
no cuadran (un campeón que falta o sobra, un trait que no existe, un color
desconocido), para no embeber datos rotos en el binario.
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
SHOP_COSTS = {1, 2, 3, 4, 5}
SPECIAL_COSTS = {7}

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
    with open(path, "w", encoding="utf-8", newline="\n") as f:
        json.dump(data, f, indent=2, ensure_ascii=False)
        f.write("\n")


def download(version, language):
    RAW_DIR.mkdir(parents=True, exist_ok=True)
    for name, dataset in (("ddragon_champions", "tft-champion"), ("ddragon_traits", "tft-trait")):
        url = DDRAGON_DATA.format(version=version, language=language, dataset=dataset)
        print(f"descargando {url}")
        write_json(RAW_DIR / f"{name}.json", fetch_json(url))
    write_json(RAW_DIR / "meta.json", {"ddragonVersion": version, "language": language})


def image_url(version, image, field):
    """URL de una imagen de Data Dragon, o None si el archivo viene vacío."""
    if not image or not image.get(field) or not image.get("group"):
        return None
    return DDRAGON_IMAGE.format(version=version, group=image["group"], file=image[field])


def check_styles(key, styles):
    errors = []
    if not styles:
        errors.append(f"trait {key}: sin breakpoints")
    for bp in styles:
        if bp["style"] not in STYLES:
            errors.append(f"trait {key}: color desconocido {bp['style']!r}")
    mins = [bp["min"] for bp in styles]
    if any(b <= a for a, b in zip(mins, mins[1:])):
        errors.append(f"trait {key}: breakpoints desordenados o repetidos {mins}")
    return errors


def build_catalog(ddragon_champions, ddragon_traits, curated, version):
    dd_champions = {c["id"]: c for c in ddragon_champions["data"].values()}
    dd_traits = {t["id"]: t for t in ddragon_traits["data"].values()}
    cur_champions, cur_traits = curated["champions"], curated["traits"]
    source = f"set{curated['set']}.json"

    errors = []
    for key in sorted(set(dd_champions) - set(cur_champions)):
        errors.append(f"{key} ({dd_champions[key]['name']}) está en Data Dragon pero falta en {source}")
    for key in sorted(set(cur_champions) - set(dd_champions)):
        errors.append(f"{key} ({cur_champions[key]['name']}) está en {source} pero no en Data Dragon")

    champions, used_traits = [], set()
    for key in sorted(set(dd_champions) & set(cur_champions)):
        dd, cur = dd_champions[key], cur_champions[key]
        unlockable = cur.get("unlockable", False)
        if not cur["traits"]:
            errors.append(f"{key} ({cur['name']}) no tiene traits")
        for trait in cur["traits"]:
            if trait not in cur_traits:
                errors.append(f"{key}: trait {trait!r} sin definir en {source}")
        used_traits.update(cur["traits"])
        if dd["cost"] not in SHOP_COSTS | SPECIAL_COSTS:
            errors.append(f"{key} ({cur['name']}) tiene un costo inesperado: {dd['cost']}")
        elif dd["cost"] in SPECIAL_COSTS and not unlockable:
            errors.append(f"{key} ({cur['name']}) cuesta {dd['cost']} y no está marcado como desbloqueable")

        champion = {
            "key": key,
            "name": cur["name"],
            "cost": dd["cost"],
            "traits": cur["traits"],
            "imageUrl": image_url(version, dd.get("image"), "icon"),
        }
        if unlockable:
            champion["unlockable"] = True
        champions.append(champion)

    traits = []
    for key in sorted(cur_traits):
        cur = cur_traits[key]
        if key not in dd_traits:
            errors.append(f"trait {key} ({cur['name']}) está en {source} pero no en Data Dragon")
        if key not in used_traits:
            errors.append(f"trait {key} ({cur['name']}) no lo tiene ningún campeón")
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
    print(f"\n{len(champions)} campeones, {len(traits)} traits")
    by_cost = {}
    for c in champions:
        by_cost[c["cost"]] = by_cost.get(c["cost"], 0) + 1
    print("por costo: " + ", ".join(f"{cost}: {n}" for cost, n in sorted(by_cost.items())))
    print(f"desbloqueables: {sum(1 for c in champions if c.get('unlockable'))}")
    print("\ntraits (revisa los breakpoints contra el juego):")
    for t in sorted(traits, key=lambda t: t["name"]):
        steps = " / ".join(f"{bp['min']} {bp['style']}" for bp in t["styles"])
        print(f"  {t['name']:<20} {steps}")


def main(argv=None):
    parser = argparse.ArgumentParser(description="Genera los datos de TFT para GTB.")
    parser.add_argument("--set", type=int, default=DEFAULT_SET, help=f"número de set (default {DEFAULT_SET})")
    parser.add_argument("--language", default=DEFAULT_LANGUAGE, help="idioma de Data Dragon, ej. en_US o es_MX")
    parser.add_argument("--version", help="versión de Data Dragon (default: la más reciente)")
    parser.add_argument("--offline", action="store_true", help="usa los archivos de scripts/etl/raw/ sin descargar")
    args = parser.parse_args(argv)

    curated_path = SCRIPT_DIR / f"set{args.set}.json"
    if not curated_path.exists():
        print(f"falta {curated_path}: crea los traits y breakpoints del set {args.set}", file=sys.stderr)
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
        print(f"los datos no cuadran, no se escribió nada:\n{e}", file=sys.stderr)
        return 1

    header = {"set": curated["set"], "patch": curated["patch"], "dataDragon": version}
    OUTPUT_DIR.mkdir(parents=True, exist_ok=True)
    write_json(OUTPUT_DIR / "champions.json", {**header, "champions": champions})
    write_json(OUTPUT_DIR / "traits.json", {**header, "traits": traits})
    report(champions, traits)
    return 0


if __name__ == "__main__":
    sys.exit(main())

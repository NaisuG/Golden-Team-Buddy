"""Tests del ETL, sin red.

Correr con: python -m unittest discover -s scripts/etl
"""

import unittest

import etl

VERSION = "16.24.1"


def ddragon_champions():
    return {"data": {
        "DA_19_Ahri": {
            "id": "DA_19_Ahri", "name": "Ahri", "cost": 4,
            "image": {"full": "DA_19_Ahri_Splash.png", "icon": "DA_19_Ahri.png", "group": "tft-champion"},
        },
        "DA_AkaliKDA19": {
            "id": "DA_AkaliKDA19", "name": "Akali", "cost": 5,
            "image": {"full": "", "icon": "", "group": "tft-champion"},
        },
        "DA_Sona19": {"id": "DA_Sona19", "name": "Sona", "cost": 7},
    }}


def ddragon_traits():
    return {"data": {
        "DA_KDA19": {"id": "DA_KDA19", "name": "K/DA", "image": {"full": "DA_KDA19.png", "group": "tft-trait"}},
        "DA_Producer": {"id": "DA_Producer", "name": "Producer"},
        # Data Dragon trae traits que ningún campeón tiene de base: no estorban.
        "DA_Superstar": {"id": "DA_Superstar", "name": "Superstar"},
    }}


def curated():
    return {
        "set": 19,
        "patch": "19.2",
        "traits": {
            "DA_KDA19": {"name": "K/DA", "styles": [{"min": 3, "style": "bronze"}, {"min": 5, "style": "silver"}]},
            "DA_Producer": {"name": "Producer", "styles": [{"min": 1, "style": "unique"}]},
        },
        "champions": {
            "DA_19_Ahri": {"name": "Ahri", "traits": ["DA_KDA19"]},
            "DA_AkaliKDA19": {"name": "Akali (K/DA)", "traits": ["DA_KDA19"], "unlockable": True},
            "DA_Sona19": {"name": "Sona", "traits": ["DA_Producer"], "unlockable": True},
        },
    }


def build(dd_champ=None, dd_traits=None, cur=None):
    return etl.build_catalog(
        dd_champ or ddragon_champions(), dd_traits or ddragon_traits(), cur or curated(), VERSION
    )


class BuildCatalogTest(unittest.TestCase):
    def test_merges_both_sources(self):
        champions, _ = build()
        self.assertEqual(champions[0], {
            "key": "DA_19_Ahri",
            "name": "Ahri",
            "cost": 4,
            "traits": ["DA_KDA19"],
            "imageUrl": "https://ddragon.leagueoflegends.com/cdn/16.24.1/img/tft-champion/DA_19_Ahri.png",
        })

    def test_curated_name_tells_repeated_champions_apart(self):
        champions, _ = build()
        self.assertEqual(champions[1]["name"], "Akali (K/DA)")

    def test_unlockable_flag(self):
        champions, _ = build()
        self.assertEqual([c.get("unlockable", False) for c in champions], [False, True, True])

    def test_empty_image_gives_no_url(self):
        champions, _ = build()
        self.assertIsNone(champions[1]["imageUrl"])

    def test_traits_keep_breakpoints_and_image(self):
        _, traits = build()
        self.assertEqual([t["key"] for t in traits], ["DA_KDA19", "DA_Producer"])
        self.assertEqual(traits[0]["styles"][1], {"min": 5, "style": "silver"})
        self.assertEqual(traits[0]["imageUrl"],
                         "https://ddragon.leagueoflegends.com/cdn/16.24.1/img/tft-trait/DA_KDA19.png")

    def test_output_does_not_depend_on_input_order(self):
        dd, cur = ddragon_champions(), curated()
        dd["data"] = dict(reversed(list(dd["data"].items())))
        cur["champions"] = dict(reversed(list(cur["champions"].items())))
        cur["traits"] = dict(reversed(list(cur["traits"].items())))
        self.assertEqual(build(), build(dd_champ=dd, cur=cur))


class BuildCatalogErrorTest(unittest.TestCase):
    def assert_data_error(self, contains, **kwargs):
        with self.assertRaises(etl.DataError) as ctx:
            build(**kwargs)
        self.assertIn(contains, str(ctx.exception))

    def test_champion_missing_in_curated(self):
        cur = curated()
        del cur["champions"]["DA_19_Ahri"]
        self.assert_data_error("falta en set19.json", cur=cur)

    def test_champion_missing_in_ddragon(self):
        dd = ddragon_champions()
        del dd["data"]["DA_19_Ahri"]
        self.assert_data_error("no en Data Dragon", dd_champ=dd)

    def test_champion_with_undefined_trait(self):
        cur = curated()
        cur["champions"]["DA_19_Ahri"]["traits"] = ["Nope"]
        self.assert_data_error("'Nope'", cur=cur)

    def test_trait_missing_in_ddragon(self):
        dd = ddragon_traits()
        del dd["data"]["DA_KDA19"]
        self.assert_data_error("trait DA_KDA19", dd_traits=dd)

    def test_trait_without_champions(self):
        cur = curated()
        cur["traits"]["DA_Superstar"] = {"name": "Superstar", "styles": [{"min": 1, "style": "unique"}]}
        self.assert_data_error("ningún campeón", cur=cur)

    def test_unknown_style(self):
        cur = curated()
        cur["traits"]["DA_KDA19"]["styles"][0]["style"] = "platinum"
        self.assert_data_error("color desconocido", cur=cur)

    def test_unsorted_breakpoints(self):
        cur = curated()
        cur["traits"]["DA_KDA19"]["styles"].reverse()
        self.assert_data_error("desordenados", cur=cur)

    def test_special_cost_must_be_unlockable(self):
        cur = curated()
        del cur["champions"]["DA_Sona19"]["unlockable"]
        self.assert_data_error("no está marcado como desbloqueable", cur=cur)

    def test_unexpected_cost(self):
        dd = ddragon_champions()
        dd["data"]["DA_19_Ahri"]["cost"] = 6
        self.assert_data_error("costo inesperado", dd_champ=dd)


if __name__ == "__main__":
    unittest.main()

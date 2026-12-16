"""Tests del ETL con datos de prueba que imitan Data Dragon y CommunityDragon.

Correr con: python -m unittest discover scripts/etl
"""

import copy
import unittest

import etl

VERSION = "16.24.1"


def ddragon_champions():
    return {"data": {
        "Maps/Shipping/Map22/Sets/TFTSet19/Shop/TFT19_Ahri": {
            "id": "TFT19_Ahri", "name": "Ahri", "tier": 2,
            "image": {"full": "TFT19_Ahri.TFT_Set19.png", "group": "tft-champion"},
        },
        "Maps/Shipping/Map22/Sets/TFTSet19/Shop/TFT19_ChoGath": {
            "id": "TFT19_ChoGath", "name": "Cho'Gath", "tier": 1,
            "image": {"full": "TFT19_ChoGath.TFT_Set19.png", "group": "tft-champion"},
        },
        # Invocación: no está en /Shop/, no debe entrar.
        "Maps/Shipping/Map22/Sets/TFTSet19/Summons/TFT19_Golem": {
            "id": "TFT19_Golem", "name": "Golem", "tier": 0,
        },
        # Campeón de otro set: no debe entrar.
        "Maps/Shipping/Map22/Sets/TFTSet18/Shop/TFT18_Zed": {
            "id": "TFT18_Zed", "name": "Zed", "tier": 5,
        },
    }}


def ddragon_traits():
    return {"data": {
        "TFT19_Mage": {"id": "TFT19_Mage", "name": "Mage", "image": {"full": "Mage.png", "group": "tft-trait"}},
    }}


def cdragon():
    return {
        "setData": [
            {"mutator": "TFTSet19_PvEMode", "number": 19, "champions": [], "traits": []},
            {
                "mutator": "TFTSet19", "number": 19,
                "champions": [
                    {"apiName": "TFT19_Ahri", "name": "Ahri", "cost": 2, "traits": ["Mage", "Star"]},
                    {"apiName": "TFT19_ChoGath", "name": "Cho'Gath", "cost": 1, "traits": ["Star"]},
                    {"apiName": "TFT19_Golem", "name": "Golem", "cost": 0, "traits": []},
                ],
                "traits": [
                    {"apiName": "TFT19_Mage", "name": "Mage", "effects": [
                        {"minUnits": 4, "maxUnits": 25000, "style": 5},
                        {"minUnits": 2, "maxUnits": 3, "style": 1},
                    ]},
                    {"apiName": "TFT19_Star", "name": "Star", "effects": [
                        {"minUnits": 2, "maxUnits": 25000, "style": 1},
                    ]},
                    {"apiName": "TFT19_Unused", "name": "Unused", "effects": [
                        {"minUnits": 1, "maxUnits": 25000, "style": 4},
                    ]},
                ],
            },
        ],
    }


def build(dd_champ=None, dd_traits=None, cd=None):
    return etl.build_catalog(
        dd_champ or ddragon_champions(), dd_traits or ddragon_traits(), cd or cdragon(), 19, VERSION
    )


class BuildCatalogTest(unittest.TestCase):
    def test_only_shop_champions_of_the_set(self):
        champions, _, _ = build()
        self.assertEqual([c["key"] for c in champions], ["TFT19_Ahri", "TFT19_ChoGath"])

    def test_champion_fields_come_from_ddragon(self):
        champions, _, _ = build()
        cho = champions[1]
        self.assertEqual(cho["name"], "Cho'Gath")
        self.assertEqual(cho["cost"], 1)
        self.assertEqual(cho["imageUrl"],
                         "https://ddragon.leagueoflegends.com/cdn/16.24.1/img/tft-champion/TFT19_ChoGath.TFT_Set19.png")

    def test_champion_traits_are_resolved_to_api_names(self):
        champions, _, _ = build()
        self.assertEqual(champions[0]["traits"], ["TFT19_Mage", "TFT19_Star"])

    def test_uses_normal_mode_set_data(self):
        # La primera entrada (PvE) está vacía; si se usara, Ahri no existiría.
        champions, _, _ = build()
        self.assertEqual(len(champions), 2)

    def test_only_traits_used_by_champions(self):
        _, traits, _ = build()
        self.assertEqual([t["key"] for t in traits], ["TFT19_Mage", "TFT19_Star"])

    def test_breakpoints_sorted_with_colors(self):
        _, traits, _ = build()
        mage = traits[0]
        self.assertEqual(mage["styles"], [
            {"style": "bronze", "min": 2, "max": 3},
            {"style": "gold", "min": 4, "max": None},
        ])
        self.assertEqual(mage["imageUrl"], "https://ddragon.leagueoflegends.com/cdn/16.24.1/img/tft-trait/Mage.png")

    def test_output_is_deterministic(self):
        first = build()
        dd = ddragon_champions()
        dd["data"] = dict(reversed(list(dd["data"].items())))
        cd = cdragon()
        cd["setData"][1]["champions"].reverse()
        cd["setData"][1]["traits"].reverse()
        self.assertEqual(first, build(dd_champ=dd, cd=cd))

    def test_cost_mismatch_is_a_warning_and_ddragon_wins(self):
        cd = cdragon()
        cd["setData"][1]["champions"][0]["cost"] = 3
        champions, _, warnings = build(cd=cd)
        self.assertEqual(champions[0]["cost"], 2)
        self.assertEqual(len(warnings), 1)


class BuildCatalogErrorTest(unittest.TestCase):
    def assert_data_error(self, contains, **kwargs):
        with self.assertRaises(etl.DataError) as ctx:
            build(**kwargs)
        self.assertIn(contains, str(ctx.exception))

    def test_shop_champion_missing_in_cdragon(self):
        cd = cdragon()
        del cd["setData"][1]["champions"][0]
        self.assert_data_error("TFT19_Ahri", cd=cd)

    def test_unknown_trait_name(self):
        cd = cdragon()
        cd["setData"][1]["champions"][1]["traits"] = ["Nope"]
        self.assert_data_error("Nope", cd=cd)

    def test_unknown_style(self):
        cd = cdragon()
        cd["setData"][1]["traits"][1]["effects"][0]["style"] = 9
        self.assert_data_error("style desconocido 9", cd=cd)

    def test_duplicated_trait_name(self):
        cd = cdragon()
        dup = copy.deepcopy(cd["setData"][1]["traits"][1])
        dup["apiName"] = "TFT19_Star_Alt"
        cd["setData"][1]["traits"].append(dup)
        self.assert_data_error("más de una definición", cd=cd)

    def test_missing_set(self):
        self.assert_data_error("no tiene el set", cd={"setData": [], "sets": {}})


class CdragonPatchTest(unittest.TestCase):
    def test_major_minor(self):
        self.assertEqual(etl.cdragon_patch("16.24.1"), "16.24")


if __name__ == "__main__":
    unittest.main()

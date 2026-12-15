import unittest

import genpoints


class Reg:
    def __init__(self, children):
        self.children = children


class PickTest(unittest.TestCase):
    def setUp(self):
        self.reg = Reg({
            "10.01": ["10.01.01", "10.01.02", "10.01.03", "10.01.04",
                      "10.01.05", "10.01.06"],
            "10.01.01": ["10.01.01.1001", "10.01.01.2001"],
            "10.01.02": ["10.01.02.2001"],
            "10.01.03": ["10.01.03.1001"],
            "10.01.04": ["10.01.04.2001"],
            "10.01.05": ["10.01.05.2001"],
            "10.01.06": ["10.01.06.1001"],
        })

    def test_candidates_skip_primary_kecamatan_first(self):
        c = genpoints.candidates(self.reg, "10.01", "10.01.01.1001")
        self.assertNotIn("10.01.01.1001", c)
        self.assertEqual(c[-1], "10.01.01.2001")
        self.assertEqual(len(set(c)), len(c))

    def test_choose_takes_the_farthest(self):
        found = [("a", (0.1, 0.0)), ("b", (5.0, 0.0)),
                 ("c", (5.1, 0.0)), ("d", (-5.0, 0.0))]
        got = genpoints.choose((0.0, 0.0), found)
        self.assertEqual([g[0] for g in got], ["c", "d"])

    def test_choose_with_few(self):
        self.assertEqual(genpoints.choose((0, 0), []), [])
        one = [("a", (1.0, 1.0))]
        self.assertEqual(genpoints.choose((0, 0), one), one)

    def test_pick_city_skips_failures(self):
        ok = {"10.01.03.1001": (0.0, 3.0), "10.01.05.2001": (0.0, -3.0),
              "10.01.06.1001": (0.0, 1.0)}

        def probe(adm4, city, delay):
            if adm4 in ok:
                return (adm4, ok[adm4], "desa", "kec")
            return None

        picks, tries = genpoints.pick_city(
            self.reg, "10.01", "10.01.01.1001", (0.0, 0.0), 0,
            probe=probe)
        self.assertEqual(len(picks), 2)
        self.assertEqual({p[0] for p in picks},
                         {"10.01.03.1001", "10.01.05.2001"})
        self.assertLessEqual(tries, genpoints.MAXTRY)


if __name__ == "__main__":
    unittest.main()

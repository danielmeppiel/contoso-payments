import unittest

from slug import slug


class SlugTest(unittest.TestCase):
    def test_words(self):
        self.assertEqual(slug("Two Words"), "two-words")


if __name__ == "__main__":
    unittest.main()

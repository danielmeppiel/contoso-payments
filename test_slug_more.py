import unittest

from slug import slug


class SlugMoreTest(unittest.TestCase):
    def test_repeated_spaces(self):
        self.assertEqual(slug("Two  Words"), "two-words")

    def test_tabs_and_surrounding_whitespace(self):
        self.assertEqual(slug(" \tTwo\t Words\t "), "two-words")

    def test_existing_separator(self):
        self.assertEqual(slug("A - B"), "a-b")

    def test_repeated_and_surrounding_dashes(self):
        self.assertEqual(slug("--A---B--"), "a-b")

    def test_titles_without_words(self):
        for title in ("", " \t ", " -- "):
            with self.subTest(title=title):
                self.assertEqual(slug(title), "")


if __name__ == "__main__":
    unittest.main()

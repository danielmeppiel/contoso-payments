import re


def slug(text):
    """Turn a title into the last part of a web address."""
    return re.sub(r"[\s-]+", "-", text.lower()).strip("-")

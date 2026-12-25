# Request: clean web addresses

`slug("Two  Words")` gives `two--words`. A title with several spaces, tabs, or spaces at its start or end
should give a clean address: words in lower case, exactly one dash between them, no dash at the start or
the end. `slug("A - B")` gives `a-b`. An empty title stays empty. `slug("Two Words")` stays `two-words`.

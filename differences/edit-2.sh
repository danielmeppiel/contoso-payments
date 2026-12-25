# The helper's own later edits, as recorded.
set -e
gofmt -w . && perl -0pi -e 's/onEdge   bool\n/onEdge   bool\n\trounded  bool \/\/ some rounding changed an amount\n/' edge.go && perl -0pi -e 's/return mul\(new\(big\.Rat\)\.SetInt\(nearest\(quo\(a, unit\)\)\), unit\)/return changed(a, mul(new(big.Rat).SetInt(nearest(quo(a, unit))), unit))/; s/return mul\(new\(big\.Rat\)\.SetInt\(floorInt\(quo\(a, cent\)\)\), cent\)/return changed(a, mul(new(big.Rat).SetInt(floorInt(quo(a, cent))), cent))/' num.go && cat >> edge.go <<'E'

func changed(from, to rat) rat {
	if from.Cmp(to) != 0 {
		rounded = true
	}
	return to
}
E
perl -0pi -e 's/\(out string, edge bool\) \{\n\tif legacy \{\n\t\tedgeLock\.Lock\(\)\n\t\tdefer edgeLock\.Unlock\(\)\n\t\tonEdge = false\n\t\tdefer func\(\) \{ edge = onEdge \}\(\)\n\t\}/(out string, edge, exact bool) {\n\tedgeLock.Lock()\n\tdefer edgeLock.Unlock()\n\tonEdge, rounded = false, false\n\tdefer func() { edge, exact = onEdge, !rounded }()/; s/return refused, false\n/return refused, false, false\n/; s/return text, false\n/return text, false, false\n/; s/want, got, edge := (.*?)make\(\[\]bool, len\(cases\)\)/want, got, edge, exact := $1make([]bool, len(cases)), make([]bool, len(cases))/; s/want\[i\], edge\[i\] = /want[i], edge[i], exact[i] = /; s/(\t\t\tif count\[k\] == 0 \{)/\t\t\tif k != "same" && exact[i] && !legacy {\n\t\t\t\tk += ", ALTHOUGH THE ORACLE ROUNDED NOTHING"\n\t\t\t}\n$1/' main.go
perl -0pi -e 's/got, _ := expect/got, _, _ := expect/' oracle_test.go

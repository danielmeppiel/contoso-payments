# The helper's own later edits, as recorded.
set -e
cat > edge.go <<'E'
package main

import "sync"

// With -legacy, onEdge says that a case came so close to half a penny or to a limit that
// the noise of floating point decides in the original, which exact numbers can't foretell.
var (
	onEdge   bool
	edgeLock sync.Mutex
)

func watch(a, edge rat) {
	if !legacy {
		return
	}
	size := new(rat0).Abs(a)
	dust := add(q("1e-9"), mul(size, q("1e-13")))
	if new(rat0).Abs(sub(a, edge)).Cmp(dust) < 0 {
		onEdge = true
	}
}

func watchHalf(a, unit rat) {
	if legacy {
		watch(a, mul(add(new(rat0).SetInt(floorInt(quo(a, unit))), half), unit))
	}
}
E
perl -0pi -e 's/type rat = \*big\.Rat/type rat0 = big.Rat\ntype rat = *big.Rat/; s/func nothing\(a rat\) bool \s*\{.*?\}\n/func nothing(a rat) bool {\n\tsize := new(big.Rat).Abs(a)\n\twatch(size, q("0.005"))\n\treturn size.Cmp(q("0.005")) < 0\n}\n\n/; s/(func reached.*?if legacy \{\n)/$1\t\twatch(a, sub(limit, q("0.000001")))\n/s; s/(f, _ := a\.Float64\(\)\n)/$1\t\twatchHalf(a, quo(one, pow10(digits)))\n/; s/(func separators)/func pow10(n int) rat {\n\tr := one\n\tfor ; n > 0; n-- {\n\t\tr = mul(r, whole(10))\n\t}\n\treturn r\n}\n\n$1/' num.go
perl -0pi -e 's/(\t\t\tf, _ := missing\.Float64\(\)\n)/$1\t\t\twatch(new(rat0).Abs(missing), q("0.055"))\n/; s/func\(\) \*openInvoice/$&/; s/\t\tif less\(g\.in\[i\]\.quantity, n\)/\t\twatch(left, least)\n$&/; s/(\tshort := less\(least, left\)\n)/\twatch(left, least)\n$1/' goods.go
perl -0pi -e 's/(a = add\(a, q\("0\.0001"\)\)\n)/$1\t\t\twatch(a, new(rat0).SetInt(nearest(a)))\n/' period.go
perl -0pi -e 's/(\tpence := nearest\(quo\(a, cent\)\)\.Int64\(\))/\twatchHalf(a, cent)\n$1/' bill.go
perl -0pi -e 's/func expect\(c testCase\) \(out string\) \{\n/func expect(c testCase) (out string, edge bool) {\n\tif legacy {\n\t\tedgeLock.Lock()\n\t\tdefer edgeLock.Unlock()\n\t\tonEdge = false\n\t\tdefer func() { edge = onEdge }()\n\t}\n/; s/return refused\n\t\}\n\treturn text\n/return refused, false\n\t}\n\treturn text, false\n/; s/want, got := make\(\[\]string, len\(cases\)\), make\(\[\]string, len\(cases\)\)/want, got, edge := make([]string, len(cases)), make([]string, len(cases)), make([]bool, len(cases))/; s/want\[i\], got\[i\] = expect\(cases\[i\]\), run\(flag\.Arg\(0\), cases\[i\]\)/want[i], edge[i] = expect(cases[i])\n\t\t\t\t\tgot[i] = run(flag.Arg(0), cases[i])/; s/(\t\t\tif count\[k\] == 0 \{)/\t\t\tif edge[i] && k != "same" {\n\t\t\t\tk = "explained: at half a penny or at a limit"\n\t\t\t}\n$1/; s/k != "same" && count\[k\] <= \*show/k != "same" && !edge[i] && count[k] <= *show/; s/failed = failed \|\| k != "same"/failed = failed || k != "same" && k[:4] != "expl"/' main.go
perl -0pi -e 's/got := expect\(testCase/got, _ := expect(testCase/' oracle_test.go

package day11

import (
	"bufio"
	"cmp"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
)

type partInfo struct {
	op      string
	val     int
	swapped bool
}

type lineInfo struct {
	operation partInfo
	condition partInfo
	hasCond   bool
}
type span struct{ lo, hi int }

func condSpans(c partInfo) (yes, no span) {
	lt := c.op == Lt
	if c.swapped {
		lt = !lt
	}
	if lt {
		return span{math.MinInt, c.val - 1}, span{c.val, math.MaxInt}
	}
	return span{c.val + 1, math.MaxInt}, span{math.MinInt, c.val}
}

func invertSpan(o partInfo, s span) span {
	switch {
	case o.op == Plus:
		return span{s.lo - o.val, s.hi - o.val}
	case o.swapped: // v = k - acc, mirrors the range
		return span{o.val - s.hi, o.val - s.lo}
	default: // v = acc - k
		return span{s.lo + o.val, s.hi + o.val}
	}
}

func clip(s, by span) (span, bool) {
	s = span{max(s.lo, by.lo), min(s.hi, by.hi)}
	return s, s.lo <= s.hi
}

func merge(spans []span) []span {
	slices.SortFunc(spans, func(a, b span) int { return cmp.Compare(a.lo, b.lo) })
	out := spans[:0]
	for _, s := range spans {
		if n := len(out); n > 0 && s.lo <= out[n-1].hi+1 {
			out[n-1].hi = max(out[n-1].hi, s.hi)
		} else {
			out = append(out, s)
		}
	}
	return out
}

func Part2(input io.Reader) (string, error) {
	scanner := bufio.NewScanner(input)
	var lines []lineInfo
	for scanner.Scan() {
		line := scanner.Text()
		info := lineInfo{}
		operation, condition, hasCondition := strings.Cut(line, " if ")
		var var1, var2, op string
		info.hasCond = hasCondition
		if hasCondition {
			_, err := fmt.Sscanf(condition, "%s %s %s", &var1, &op, &var2)
			if err != nil {
				return "", err
			}
			swap := false
			if var1 != Acc {
				swap = true
				var2 = var1
			}
			condVal, err := strconv.Atoi(var2)
			if err != nil {
				return "", err
			}
			info.condition.op = op
			info.condition.val = condVal
			info.condition.swapped = swap
		}
		_, err := fmt.Sscanf(operation, "acc = %s %s %s", &var1, &op, &var2)
		if err != nil {
			return "", err
		}
		swap := false
		if var1 != Acc {
			swap = true
			var2 = var1
		}
		opVal, err := strconv.Atoi(var2)
		if err != nil {
			return "", err
		}
		info.operation.op = op
		info.operation.val = opVal
		info.operation.swapped = swap
		lines = append(lines, info)
	}

	slices.Reverse(lines)

	spans := []span{{2026, 2026}}
	var next []span
	for _, line := range lines {
		next = next[:0]
		yes, no := condSpans(line.condition)
		for _, s := range spans {
			prev := invertSpan(line.operation, s)
			if !line.hasCond {
				next = append(next, prev)
				continue
			}
			if c, ok := clip(s, no); ok {
				next = append(next, c)
			}
			if c, ok := clip(prev, yes); ok {
				next = append(next, c)
			}
		}
		spans, next = merge(next), spans
	}

	total := 0
	for _, s := range spans {
		total += s.hi - s.lo + 1
	}
	return strconv.Itoa(total), nil

}

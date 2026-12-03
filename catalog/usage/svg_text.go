package usage

import (
	"fmt"
	"strings"
)

// fitRanking shares the row between its name and right-aligned count. Keep the
// full name first, compact the count if needed, then ellipsize the name.
func fitRanking(name string, count int64, width float64) (string, string) {
	value := displayCount(count)
	if labelWidth(name)+labelWidth(value)+8 > width && count >= 1000 {
		divisor, suffix := 1000.0, "k"
		if count >= 1000000 {
			divisor, suffix = 1000000, "M"
		}
		compact := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", float64(count)/divisor), "0"), ".") + suffix
		if labelWidth(compact) < labelWidth(value) {
			value = compact
		}
	}
	available := width - labelWidth(value) - 8
	if labelWidth(name) > available {
		runes := []rune(name)
		for len(runes) > 0 && labelWidth(string(runes)+"…") > available {
			runes = runes[:len(runes)-1]
		}
		name = strings.TrimSpace(string(runes)) + "…"
	}
	return name, value
}

// ASCII advance widths from the shipped Roboto font, in thousandths of an em.
// This measures proportional labels at 12px instead of imposing a character cap.
var labelAdvances = [...]uint16{
	248, 258, 320, 616, 562, 732, 622, 175, 342, 348, 431, 567, 197, 276, 264, 413,
	562, 562, 562, 562, 562, 562, 562, 562, 562, 562, 242, 211, 508, 549, 523, 473,
	898, 652, 623, 651, 656, 568, 553, 681, 713, 272, 552, 627, 539, 873, 713, 688,
	631, 688, 616, 594, 597, 648, 637, 887, 627, 601, 599, 265, 411, 265, 418, 451,
	309, 544, 562, 523, 564, 530, 348, 562, 551, 243, 239, 507, 243, 877, 552, 570,
	562, 568, 339, 516, 327, 551, 484, 751, 496, 473, 496, 338, 244, 338, 680,
}

func labelWidth(label string) float64 {
	var width float64
	for _, r := range label {
		switch {
		case r >= 32 && r <= 126:
			width += float64(labelAdvances[r-32]) * .012
		case r == '…':
			width += 12
		default:
			width += 7.2
		}
	}
	return width
}

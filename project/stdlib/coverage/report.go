package coverage

import "fmt"

// FormatPercent formats coverage as a percentage.
func FormatPercent(covered, total int) string {
	if total == 0 {
		return "0.0%"
	}
	return fmt.Sprintf("%.1f%%", float64(covered)*100/float64(total))
}

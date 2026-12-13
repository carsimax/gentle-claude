package ledger

import "sort"

// Uncategorized is the category of entries without one.
const Uncategorized = "uncategorized"

func categoryOf(e Entry) string {
	if e.Category == "" {
		return Uncategorized
	}
	return e.Category
}

// SpendByCategory sums the debits by category. A non-empty month (YYYY-MM)
// restricts it to the entries dated in that month; entries without a date
// never match a month.
func SpendByCategory(entries []Entry, month string) map[string]int64 {
	out := map[string]int64{}
	for _, e := range entries {
		if e.Kind != "debit" {
			continue
		}
		if month != "" && (len(e.Date) < 7 || e.Date[:7] != month) {
			continue
		}
		out[categoryOf(e)] += e.AmountCents
	}
	return out
}

// Over is a category whose spending is above its limit.
type Over struct {
	Category     string
	Spent, Limit int64
}

// OverBudget returns, sorted by category, the categories whose total debits
// are strictly above their limit.
func OverBudget(entries []Entry, limits map[string]int64) []Over {
	spent := SpendByCategory(entries, "")
	var out []Over
	for cat, limit := range limits {
		if spent[cat] > limit {
			out = append(out, Over{Category: cat, Spent: spent[cat], Limit: limit})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Category < out[j].Category })
	return out
}

// SortedCategories returns the keys of m in alphabetical order.
func SortedCategories(m map[string]int64) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

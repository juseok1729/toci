package app

import (
	"strings"
	"unicode"

	"github.com/sahilm/fuzzy"

	"toci/internal/registry"
)

// resourceCategories groups registry resource kinds under a heading for
// the ":" resource search's tree picker — the same shape OCI's own
// console groups its left nav into. Order here is both the category
// display order and, within a category, the resource display order.
var resourceCategories = []struct {
	name string
	keys []string
}{
	{"Compute", []string{"instance"}},
	{"Network", []string{
		"vcn", "subnet", "route-table", "security-list", "nsg",
		"drg", "drg-attachment", "drg-route-table", "drg-route-distribution",
		"lb", "lb-listener", "lb-backend-set", "lb-routing-policy", "lb-rule-set",
		"lb-path-route-set", "lb-certificate", "lb-hostname",
	}},
	// "Gateways" first entry is the combined view (GatewayResource) — every
	// Internet/NAT/Service gateway merged into one list — followed by each
	// type on its own, for picking just one.
	{"Gateways", []string{"gateway", "igw", "nat-gateway", "service-gateway"}},
	{"Storage", []string{"block-volume", "boot-volume", "file-system", "bucket"}},
	{"Containers", []string{"oke", "oke-node-pool"}},
	{"Database", []string{"db-system", "adb", "mysql", "exadata", "exascale"}},
	// Compartment is last, not first — global scope ("c") already lets
	// users switch compartments anytime, so nudging them to pick one here
	// before browsing resources just adds friction.
	{"Governance", []string{"recent", "compartment"}},
}

// resourcePickerItems flattens resources into the tree picker's rows:
// a category header (key "") followed by each of its resources, connector
// glyphs included. currentKey marks the active resource with "●". With a
// non-empty query, a leaf is kept if the query fuzzy-matches its own label,
// its category's name, or one of its resourceSearchAliases — checked as
// separate matches, not one against a concatenated string, which let a
// query match by pulling characters from both halves at once (e.g. "vcn"
// matching "Go[v]ernan[c]e/Compart[n]ents" — a real reported bug, since
// neither "Governance" nor "Compartments" has anything to do with VCNs).
//
// Any resource key registry.All() defines but resourceCategories doesn't
// mention (a new resource kind someone forgot to categorize here) is filed
// under "Other" rather than silently disappearing from the picker.
func resourcePickerItems(resources []registry.Resource, currentKey, query string) []pickerItem {
	byKey := make(map[string]registry.Resource, len(resources))
	for _, r := range resources {
		byKey[r.Key()] = r
	}

	type leaf struct {
		category string
		res      registry.Resource
	}
	var leaves []leaf
	seen := make(map[string]bool, len(resources))
	for _, cat := range resourceCategories {
		for _, key := range cat.keys {
			if r, ok := byKey[key]; ok {
				leaves = append(leaves, leaf{cat.name, r})
				seen[key] = true
			}
		}
	}
	for _, r := range resources {
		if !seen[r.Key()] {
			leaves = append(leaves, leaf{"Other", r})
		}
	}

	kept := leaves
	if query != "" {
		labels := make([]string, len(leaves))
		categories := make([]string, len(leaves))
		aliases := make([]string, len(leaves))
		for i, l := range leaves {
			labels[i] = l.res.Label()
			categories[i] = l.category
			// Joined into one string per leaf rather than matched alias by
			// alias: fuzzy.Find takes one candidate string per leaf, and a
			// query only ever needs to match at least one of a resource's
			// aliases, not all of them at once.
			aliases[i] = strings.Join(resourceSearchAliases[l.res.Key()], " ")
		}
		matched := make([]bool, len(leaves))
		mark := func(candidates []string, matches fuzzy.Matches) {
			for _, mm := range matches {
				// fuzzy.Find's subsequence matching is lenient enough that
				// a short query can accidentally match an unrelated
				// candidate by pulling scattered letters out of the
				// middle of it — "adb" matching "Lo[a]a[d] [B]alancers"
				// (score even came out positive) and "dbcs" matching
				// "Loa[d] [B]alan[c]er[s]" were both reported false
				// positives. Requiring the match's first character to
				// land on a word boundary (the very start, or right after
				// a space) keeps it to what a user actually means by
				// typing a query's first letter: the resource's own
				// initial, or one of its words' — not some letter buried
				// mid-word that merely happens to match.
				if matchStartsAtWordBoundary(candidates[mm.Index], mm.MatchedIndexes) {
					matched[mm.Index] = true
				}
			}
		}
		mark(labels, fuzzy.Find(query, labels))
		mark(categories, fuzzy.Find(query, categories))
		mark(aliases, fuzzy.Find(query, aliases))
		// Iterating matched in index order (rather than sorting fuzzy.Find's
		// own score-ranked results) keeps leaves in resourceCategories'
		// declared order — a query must narrow which rows show, not
		// reshuffle categories together.
		kept = nil
		for i, ok := range matched {
			if ok {
				kept = append(kept, leaves[i])
			}
		}
	}

	var items []pickerItem
	for i := 0; i < len(kept); {
		category := kept[i].category
		j := i
		for j < len(kept) && kept[j].category == category {
			j++
		}
		items = append(items, pickerItem{label: category})
		for k := i; k < j; k++ {
			connector := "├─ "
			if k == j-1 {
				connector = "└─ "
			}
			r := kept[k].res
			items = append(items, pickerItem{
				key:       r.Key(),
				label:     r.Label(),
				glyph:     connector,
				isCurrent: r.Key() == currentKey,
			})
		}
		i = j
	}
	return items
}

// matchStartsAtWordBoundary reports whether a fuzzy.Find match's first hit
// (matchedIndexes[0], into s) lands at the very start of s or right after
// a space — i.e. some word's initial letter — rather than buried in the
// middle of one.
func matchStartsAtWordBoundary(s string, matchedIndexes []int) bool {
	if len(matchedIndexes) == 0 {
		return false
	}
	i := matchedIndexes[0]
	if i == 0 {
		return true
	}
	r := []rune(s)
	return i > 0 && i <= len(r) && unicode.IsSpace(r[i-1])
}

// pickerLeafCount counts the selectable (non-category-header) items in a
// resourcePickerItems result, for the "n/total" count in the picker's
// title bar.
func pickerLeafCount(items []pickerItem) int {
	n := 0
	for _, it := range items {
		if it.key != "" {
			n++
		}
	}
	return n
}

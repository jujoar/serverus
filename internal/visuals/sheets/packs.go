package sheets

import (
	"slices"
	"strings"
)

// packColumns is a table headed "<heading> | Credits | Notes", as the older
// community sheet has it: a name, then one or more links to it.
type packColumns struct{ name, credit, notes int }

func packHeader(row []Cell) (packColumns, bool) {
	t := packColumns{-1, -1, -1}
	for i, cell := range row {
		switch name := header(cell); {
		case address(cell) != "" || name == "source":
			return t, false
		case (name == "credit" || name == "credits") && t.credit < 0:
			t.credit = i
		case (name == "note" || name == "notes") && t.notes < 0:
			t.notes = i
		case name != "" && t.name < 0:
			t.name = i
		}
	}
	return t, t.name >= 0 && t.credit > t.name && t.notes > t.credit
}

// packs reads such tables; false if the tab has none. A row that names
// something without linking it heads what follows, except the one right below
// the header, which explains the columns.
func (c *collector) packs(tab Tab) bool {
	var t packColumns
	var section, name string
	found, legend := false, false
	for r, row := range tab.Rows {
		if next, ok := packHeader(row); ok {
			t, found, legend = next, true, true
			section, name = cellAt(row, t.name).Text, ""
			c.take(r, row)
			continue
		}
		if !found || !slices.ContainsFunc(row, func(cell Cell) bool { return cell.Text != "" }) {
			continue
		}
		var links []int
		for column := t.name; column < t.credit; column++ {
			if address(cellAt(row, column)) != "" {
				links = append(links, column)
			}
		}
		title := cellAt(row, t.name).Text
		if len(links) == 0 {
			if title != "" && !legend {
				section, name = title, ""
			}
			legend = false
			continue
		}
		legend = false
		if title != "" && !slices.Contains(links, t.name) {
			name = title // a merged cell names the rows below it too
		}
		for _, column := range links {
			cell := cellAt(row, column)
			if name == "" || social(address(cell)) {
				continue
			}
			label := cell.Text
			if slices.Contains(vague, header(cell)) || strings.EqualFold(label, "gdrive") || webLink(label) != "" {
				label = ""
			}
			target := targetOf(name, section)
			if target == "" {
				target = TargetPack
			}
			for _, used := range []int{t.name, column, t.credit, t.notes} {
				c.used[[2]int{r, used}] = true
			}
			c.add(Item{Kind: KindLink, Tab: tab.Name, Section: section, Label: label, Title: name,
				URL: address(cell), Target: target, Credit: cellAt(row, t.credit).Text, Notes: cellAt(row, t.notes).Text})
		}
	}
	return found
}

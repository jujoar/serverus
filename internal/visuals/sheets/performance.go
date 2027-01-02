package sheets

import "strings"

// block is one "Source | Entire Set | Singles | Credit | Notes" table; several
// may stand side by side.
type block struct {
	from, to      int // columns, to not included
	entire        int // -1 where it has none
	singles       int
	credit, notes int
	section, name string
	labels        map[int]string
}

// blocks reads the tables a header row starts.
func blocks(row []Cell) []block {
	var found []block
	for i, cell := range row {
		name := header(cell)
		if name == "source" {
			if len(found) > 0 {
				found[len(found)-1].to = i
			}
			found = append(found, block{from: i, to: maxColumns, entire: -1, singles: -1, credit: -1, notes: -1, labels: map[int]string{}})
			continue
		}
		if len(found) == 0 {
			continue
		}
		b := &found[len(found)-1]
		switch {
		case strings.HasPrefix(name, "entire set"):
			b.entire, b.labels[i] = i, cell.Text
		case strings.HasPrefix(name, "single"):
			b.singles, b.labels[i] = i, cell.Text
		case strings.Contains(name, "credit") && b.credit < 0:
			b.credit = i
		case strings.HasPrefix(name, "note") && b.notes < 0:
			b.notes = i
		}
	}
	var kept []block
	for _, b := range found {
		if b.entire >= 0 || b.singles >= 0 {
			kept = append(kept, b)
		}
	}
	return kept
}

// heading is the title above a header row: the nearest row, up to three above,
// with one text cell over the block.
func heading(rows [][]Cell, r int, b block) string {
	for above := r - 1; above >= 0 && above >= r-3; above-- {
		var texts []Cell
		for column := b.from; column < b.to && column < len(rows[above]); column++ {
			if rows[above][column].Text != "" {
				texts = append(texts, rows[above][column])
			}
		}
		if len(texts) == 1 && address(texts[0]) == "" {
			return texts[0].Text
		}
		if len(texts) > 0 {
			break
		}
	}
	return ""
}

// performance reads the "Performance Mode" tables of a tab; false if it has none.
func (c *collector) performance(tab Tab) bool {
	var current []block
	found := false
	for r, row := range tab.Rows {
		if next := blocks(row); len(next) > 0 {
			for i := range next {
				next[i].section = heading(tab.Rows, r, next[i])
			}
			current, found = next, true
			c.take(r, row)
			continue
		}
		for i := range current {
			c.blockRow(tab.Name, r, row, &current[i])
		}
	}
	return found
}

func (c *collector) blockRow(tab string, r int, row []Cell, b *block) {
	source := cellAt(row, b.from)
	if source.Text != "" {
		b.name = source.Text // a merged cell names the rows below it too
	}
	for _, column := range []int{b.entire, b.singles} {
		cell := cellAt(row, column)
		link := address(cell)
		if column < 0 || link == "" || b.name == "" {
			continue
		}
		for _, used := range []int{b.from, column, b.credit, b.notes} {
			c.used[[2]int{r, used}] = true
		}
		target := targetOf(b.name, b.section)
		if target == "" {
			target = TargetPack
		}
		c.add(Item{Kind: KindLink, Tab: tab, Section: b.section, Label: b.labels[column], Title: b.name, URL: link,
			Target: target, Credit: cellAt(row, b.credit).Text, Notes: cellAt(row, b.notes).Text})
	}
}

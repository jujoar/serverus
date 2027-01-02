package sheets

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

type xmlRow struct {
	Number int `xml:"r,attr"`
	Cells  []struct {
		Ref     string   `xml:"r,attr"`
		Type    string   `xml:"t,attr"`
		Value   string   `xml:"v"`
		Inline  richText `xml:"is"`
		Formula struct {
			Text   string `xml:",chardata"`
			Shared string `xml:"si,attr"`
		} `xml:"f"`
	} `xml:"c"`
}

// grid collects the cells of a worksheet.
type grid struct {
	w        *workbook
	rows     [][]Cell
	formulas map[string]string // shared formulas, by their index
}

// at returns the cell at a position, growing the grid; nil beyond its bounds.
func (g *grid) at(column, row int) *Cell {
	if column < 0 || column >= maxColumns || row < 0 || row >= maxRows {
		return nil
	}
	for len(g.rows) <= row {
		g.rows = append(g.rows, nil)
	}
	for len(g.rows[row]) <= column {
		if g.w.cells == maxCells {
			return nil
		}
		g.w.cells++
		g.rows[row] = append(g.rows[row], Cell{})
	}
	return &g.rows[row][column]
}

func (g *grid) add(r xmlRow, number int) {
	column := 0
	for _, c := range r.Cells {
		row := number
		if col, at, ok := position(c.Ref); ok {
			column, row = col, at
		}
		text := c.Value
		switch c.Type {
		case "s":
			var i int
			if _, err := fmt.Sscan(c.Value, &i); err == nil && i >= 0 && i < len(g.w.shared) {
				text = g.w.shared[i]
			}
		case "inlineStr":
			text = c.Inline.String()
		case "", "n": // a song titled 1234 is a number to Google, stored as "1234.0"
			text = strings.TrimSuffix(text, ".0")
		}
		formula := c.Formula.Text
		if id := c.Formula.Shared; id != "" {
			if formula != "" {
				g.formulas[id] = formula
			}
			formula = g.formulas[id]
		}
		link, label := hyperlinkFormula(formula)
		if text == "" {
			text = label
		}
		if cell := g.at(column, row); cell != nil && (text != "" || link != "") {
			*cell = Cell{Text: strings.TrimSpace(text), Link: webLink(link)}
		}
		column++
	}
}

// link gives the cells of a reference such as "B2" or "B2:B4" an address.
func (g *grid) link(ref, address string) {
	from, to, isRange := strings.Cut(ref, ":")
	if !isRange {
		to = from
	}
	c1, r1, ok1 := position(from)
	c2, r2, ok2 := position(to)
	if !ok1 || !ok2 || address == "" || c2-c1 > maxColumns || r2-r1 > 1000 {
		return
	}
	for row := r1; row <= r2; row++ {
		for column := c1; column <= c2; column++ {
			// Only cells that show something: a range may cover empty ones.
			if row < len(g.rows) && column >= 0 && column < len(g.rows[row]) && g.rows[row][column].Text != "" {
				g.rows[row][column].Link = address
			} else if !isRange {
				if cell := g.at(column, row); cell != nil {
					cell.Link = address
				}
			}
		}
	}
}

func (w *workbook) worksheet(part string) ([][]Cell, error) {
	rels, err := w.relationships(part)
	if err != nil {
		return nil, err
	}
	r, err := w.open(part)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	g := &grid{w: w, formulas: map[string]string{}}
	decoder := xml.NewDecoder(r)
	number := -1
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return g.rows, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %s: %w", ErrNotSheet, part, err)
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		switch start.Name.Local {
		case "row":
			var row xmlRow
			if err := decoder.DecodeElement(&row, &start); err != nil {
				return nil, fmt.Errorf("%w: %s: %w", ErrNotSheet, part, err)
			}
			if number++; row.Number > 0 {
				number = row.Number - 1
			}
			g.add(row, number)
		case "hyperlink": // after the cells in the file
			ref, id := "", ""
			for _, a := range start.Attr {
				switch {
				case a.Name.Local == "ref":
					ref = a.Value
				case a.Name.Local == "id" && a.Name.Space != "":
					id = a.Value
				}
			}
			g.link(ref, webLink(rels[id].target))
		}
	}
}

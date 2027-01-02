package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// CatalogSheet is a community sheet of the visuals catalog.
type CatalogSheet struct {
	ID          string
	Name        string
	URL         string // "" for an uploaded file
	Layout      string
	Items       int // set by CatalogSheets
	RefreshedAt time.Time
}

// CatalogItem is one entry of a sheet; Data is its JSON.
type CatalogItem struct {
	ID      string
	SheetID string
	Kind    string
	Data    string
}

// SaveCatalogSheet adds a sheet, or replaces the entries of one already there,
// which keeps its place in the list.
func (d *DB) SaveCatalogSheet(ctx context.Context, sheet CatalogSheet, items []CatalogItem) error {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("save catalog sheet: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO catalog_sheets (id, name, url, layout) VALUES (?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET name = excluded.name, url = excluded.url, layout = excluded.layout,
			refreshed_at = CURRENT_TIMESTAMP`, sheet.ID, sheet.Name, sheet.URL, sheet.Layout); err != nil {
		return fmt.Errorf("save catalog sheet %q: %w", sheet.ID, err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM catalog_items WHERE sheet_id = ?`, sheet.ID); err != nil {
		return fmt.Errorf("clear catalog sheet %q: %w", sheet.ID, err)
	}
	insert, err := tx.PrepareContext(ctx,
		`INSERT OR IGNORE INTO catalog_items (id, sheet_id, position, kind, data) VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("save catalog entries: %w", err)
	}
	defer insert.Close()
	for i, item := range items {
		if _, err := insert.ExecContext(ctx, item.ID, sheet.ID, i, item.Kind, item.Data); err != nil {
			return fmt.Errorf("save catalog entry: %w", err)
		}
	}
	return tx.Commit()
}

// CatalogSheets lists the sheets in the order they were added.
func (d *DB) CatalogSheets(ctx context.Context) ([]CatalogSheet, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT s.id, s.name, s.url, s.layout, s.refreshed_at, COUNT(i.id)
		FROM catalog_sheets s LEFT JOIN catalog_items i ON i.sheet_id = s.id
		GROUP BY s.id ORDER BY s.added_at, s.rowid`)
	if err != nil {
		return nil, fmt.Errorf("list catalog sheets: %w", err)
	}
	defer rows.Close()
	sheets := []CatalogSheet{}
	for rows.Next() {
		var s CatalogSheet
		if err := rows.Scan(&s.ID, &s.Name, &s.URL, &s.Layout, &s.RefreshedAt, &s.Items); err != nil {
			return nil, fmt.Errorf("scan catalog sheet: %w", err)
		}
		sheets = append(sheets, s)
	}
	return sheets, rows.Err()
}

// CatalogItems returns every entry, by sheet and then as the sheet has them.
func (d *DB) CatalogItems(ctx context.Context) ([]CatalogItem, error) {
	rows, err := d.db.QueryContext(ctx, `SELECT i.id, i.sheet_id, i.kind, i.data FROM catalog_items i
		JOIN catalog_sheets s ON s.id = i.sheet_id ORDER BY s.added_at, s.rowid, i.position`)
	if err != nil {
		return nil, fmt.Errorf("list catalog entries: %w", err)
	}
	defer rows.Close()
	var items []CatalogItem
	for rows.Next() {
		var i CatalogItem
		if err := rows.Scan(&i.ID, &i.SheetID, &i.Kind, &i.Data); err != nil {
			return nil, fmt.Errorf("scan catalog entry: %w", err)
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

// CatalogItem returns one entry; false if there is none of that ID.
func (d *DB) CatalogItem(ctx context.Context, id string) (CatalogItem, bool, error) {
	var i CatalogItem
	err := d.db.QueryRowContext(ctx, `SELECT id, sheet_id, kind, data FROM catalog_items WHERE id = ?`, id).
		Scan(&i.ID, &i.SheetID, &i.Kind, &i.Data)
	if errors.Is(err, sql.ErrNoRows) {
		return CatalogItem{}, false, nil
	}
	if err != nil {
		return CatalogItem{}, false, fmt.Errorf("get catalog entry %q: %w", id, err)
	}
	return i, true, nil
}

// DeleteCatalogSheet removes a sheet and its entries; false if it is not there.
func (d *DB) DeleteCatalogSheet(ctx context.Context, id string) (bool, error) {
	res, err := d.db.ExecContext(ctx, `DELETE FROM catalog_sheets WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("delete catalog sheet %q: %w", id, err)
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

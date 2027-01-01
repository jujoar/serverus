package setlists

import (
	"cmp"
	"context"
	"slices"

	"serverus/internal/db"
	"serverus/internal/yarg"
)

// Resolve settles a file changed outside Serverus: "import" takes the file's
// songs into the setlist, "overwrite" writes the setlist over the file.
func (m *Manager) Resolve(ctx context.Context, id, action, target, nodeID string, lookup Lookup) error {
	if action != "import" && action != "overwrite" {
		return ErrAction
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	f := formatOf(target)
	s, err := m.store.GetSetlist(ctx, id)
	if err != nil {
		return err
	}
	rows, err := m.store.SetlistFiles(ctx, f.target)
	if err != nil {
		return err
	}
	row, dir := rows[id], m.dirOf(f.target)
	if row.Dir != dir || row.Name == "" {
		return ErrNoFile
	}
	data, err := readFile(join(dir, row.Name))
	if err != nil {
		return ErrNoFile
	}
	if !f.readable(data) {
		if f.target == YARG {
			return yarg.ErrPlaylist
		}
		return ErrHeader
	}
	if action == "import" {
		in, err := f.read(row.Name, data)
		if err != nil {
			return err
		}
		// Looked up before the change: lookup may read the store, which has one
		// connection, and the change holds it.
		next := keepUnheld(fill(ctx, in.items, s.Items, lookup), s.Items, f.holds)
		s, err = m.store.ChangeSetlist(ctx, id, nodeID, func(s *db.Setlist) error {
			s.Items = next
			return nil
		})
		if err != nil {
			return err
		}
	} else {
		if data, err = f.encode(s); err != nil {
			return err
		}
		if err := writeFile(join(dir, row.Name), data, f.readable); err != nil {
			return err
		}
	}
	row.Digest, row.Revision = digest(data), s.Revision()
	if err := m.store.SetSetlistFile(ctx, row); err != nil {
		return err
	}
	_, err = m.apply(ctx)
	return err
}

// fill completes the songs of a file with what old says of them, and asks lookup
// about the rest.
func fill(ctx context.Context, items, old []db.SetlistItem, lookup Lookup) []db.SetlistItem {
	known := map[string]db.SetlistItem{}
	for _, item := range old {
		for _, hash := range []string{item.MD5, item.SHA1} {
			if hash != "" {
				known[hash] = item
			}
		}
	}
	out := make([]db.SetlistItem, len(items))
	var unknown []string
	for i, item := range items {
		was := known[cmp.Or(item.MD5, item.SHA1)]
		item.MD5, item.SHA1 = cmp.Or(item.MD5, was.MD5), cmp.Or(item.SHA1, was.SHA1)
		item.Speed = ClampSpeed(cmp.Or(item.Speed, was.Speed))
		item.Title, item.Artist = was.Title, was.Artist
		if item.Title == "" || item.MD5 == "" || item.SHA1 == "" {
			unknown = append(unknown, cmp.Or(item.MD5, item.SHA1))
		}
		out[i] = item
	}
	if len(unknown) == 0 || lookup == nil {
		return out
	}
	slices.Sort(unknown)
	found, _ := lookup(ctx, slices.Compact(unknown))
	for i := range out {
		chart, ok := found[cmp.Or(out[i].MD5, out[i].SHA1)]
		if !ok {
			continue
		}
		out[i].MD5, out[i].SHA1 = cmp.Or(out[i].MD5, chart.MD5), cmp.Or(out[i].SHA1, chart.SHA1)
		if out[i].Title == "" {
			out[i].Title, out[i].Artist = chart.Title, chart.Artist
		}
	}
	return out
}

// keepUnheld puts back, near where they were, the songs of old that a file of
// this kind could not have held.
func keepUnheld(next, old []db.SetlistItem, holds func(db.SetlistItem) bool) []db.SetlistItem {
	for i, item := range old {
		if holds(item) || slices.ContainsFunc(next, func(n db.SetlistItem) bool {
			return item.MD5 != "" && n.MD5 == item.MD5 || item.SHA1 != "" && n.SHA1 == item.SHA1
		}) {
			continue
		}
		next = slices.Insert(next, min(i, len(next)), item)
	}
	return next
}

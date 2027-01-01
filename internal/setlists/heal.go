package setlists

import (
	"cmp"
	"context"
	"maps"
	"slices"
)

// Chart is what the library says of a hash.
type Chart struct{ MD5, SHA1, Title, Artist string }

// Lookup finds charts of the library by MD5 or SHA-1. complete is false while
// songs are still to be read, so that one not found may yet be there.
type Lookup func(ctx context.Context, hashes []string) (found map[string]Chart, complete bool)

// SetLibrary lets Apply give songs the hashes they lack, and point them at
// charts this node has rewritten, as changed by nodeID.
func (m *Manager) SetLibrary(lookup Lookup, nodeID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lookup, m.nodeID = lookup, nodeID
}

// heal brings the hashes of the stored setlists up to date with the library. A
// failure is only logged: the files are written with what there is.
func (m *Manager) heal(ctx context.Context) {
	m.mu.Lock()
	lookup, nodeID := m.lookup, m.nodeID
	m.mu.Unlock()
	if lookup == nil {
		return
	}
	if err := m.healWith(ctx, lookup, nodeID); err != nil && ctx.Err() == nil {
		m.logger.Warn("setlist hashes not updated", "err", err)
	}
}

func (m *Manager) healWith(ctx context.Context, lookup Lookup, nodeID string) error {
	lists, err := m.store.ListSetlists(ctx, false)
	if err != nil {
		return err
	}
	swaps := map[string]string{}
	if !m.mirror() {
		if swaps, err = m.store.ChartSwaps(ctx); err != nil {
			return err
		}
	}
	wanted := map[string]bool{}
	for _, s := range lists {
		for _, item := range s.Items {
			if item.MD5 == "" || item.SHA1 == "" {
				wanted[cmp.Or(item.MD5, item.SHA1)] = true
			}
			for _, hash := range []string{item.MD5, item.SHA1} {
				if next := swaps[hash]; next != "" {
					wanted[hash], wanted[next] = true, true
				}
			}
		}
	}
	if len(wanted) == 0 {
		return nil
	}
	found, complete := lookup(ctx, slices.Sorted(maps.Keys(wanted)))
	// A chart is only given up for its rewrite once it is surely gone.
	if complete {
		use := map[string]string{}
		for old, next := range swaps {
			_, here := found[old]
			if _, there := found[next]; !here && there {
				use[old] = next
			}
		}
		if n, err := m.store.SwapSetlistHashes(ctx, use, nodeID); err != nil {
			return err
		} else if n > 0 {
			if lists, err = m.store.ListSetlists(ctx, false); err != nil {
				return err
			}
		}
	}
	for _, s := range lists {
		changed := false
		for i, item := range s.Items {
			chart, ok := found[cmp.Or(item.MD5, item.SHA1)]
			if !ok || item.MD5 != "" && (item.SHA1 != "" || chart.SHA1 == "") || item.MD5 == "" && chart.MD5 == "" {
				continue
			}
			s.Items[i].MD5, s.Items[i].SHA1, changed = cmp.Or(item.MD5, chart.MD5), cmp.Or(item.SHA1, chart.SHA1), true
		}
		if changed {
			if err := m.store.FillSetlistHashes(ctx, s.ID, s.Items); err != nil {
				return err
			}
		}
	}
	return nil
}

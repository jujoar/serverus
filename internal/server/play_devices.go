package server

import (
	"cmp"
	"slices"
	"strings"

	"serverus/internal/db"
)

// playDevice is one choice of the Recent view's device filter.
type playDevice struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// playDevices returns the devices plays are of and the key of each play's.
// A device is its node ID; a play without one counts with the only device of its
// name, and is otherwise a device known by that name. plays are newest first,
// so that the latest name of a device is the one shown.
func playDevices(plays []db.Play) ([]playDevice, []string) {
	ids := map[string]map[string]bool{} // by name
	for _, p := range plays {
		if p.DeviceID != "" {
			if ids[p.DeviceName] == nil {
				ids[p.DeviceName] = map[string]bool{}
			}
			ids[p.DeviceName][p.DeviceID] = true
		}
	}
	devices, keys := []playDevice{}, make([]string, len(plays))
	seen := map[string]bool{}
	for i, p := range plays {
		key := p.DeviceID
		if key == "" {
			key = p.DeviceName
			if len(ids[p.DeviceName]) == 1 {
				for id := range ids[p.DeviceName] {
					key = id
				}
			}
		}
		keys[i] = key
		if !seen[key] {
			seen[key] = true
			devices = append(devices, playDevice{Key: key, Name: p.DeviceName})
		}
	}
	// Two devices of one name are told apart by the start of their ID.
	named := map[string]int{}
	for _, d := range devices {
		named[d.Name]++
	}
	for i, d := range devices {
		if named[d.Name] > 1 && d.Key != d.Name {
			devices[i].Name = d.Name + " (" + d.Key[:min(4, len(d.Key))] + ")"
		}
	}
	slices.SortFunc(devices, func(a, b playDevice) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.Key, b.Key))
	})
	return devices, keys
}

// ofDevice keeps the plays of one device. want is its key or, as before there
// were keys, its name.
func ofDevice(plays []db.Play, keys []string, want string) ([]db.Play, []string) {
	isKey := slices.Contains(keys, want)
	outPlays, outKeys := []db.Play{}, []string{}
	for i, p := range plays {
		if keys[i] == want || (!isKey && p.DeviceName == want) {
			outPlays, outKeys = append(outPlays, p), append(outKeys, keys[i])
		}
	}
	return outPlays, outKeys
}

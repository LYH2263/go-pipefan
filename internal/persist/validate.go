package persist

import "fmt"

// DiffNames 比较 sink 名集合。
func DiffNames(a, b Snapshot) (added, removed []string) {
	am := map[string]struct{}{}
	bm := map[string]struct{}{}
	for _, s := range a.Sinks {
		am[s.Name] = struct{}{}
	}
	for _, s := range b.Sinks {
		bm[s.Name] = struct{}{}
	}
	for n := range bm {
		if _, ok := am[n]; !ok {
			added = append(added, n)
		}
	}
	for n := range am {
		if _, ok := bm[n]; !ok {
			removed = append(removed, n)
		}
	}
	return added, removed
}

// RequireDefault 确保有默认。
func RequireDefault(snap Snapshot) error {
	if snap.DefaultSink == "" {
		if len(snap.Sinks) == 0 {
			return fmt.Errorf("persist: no default and no sinks")
		}
		return nil
	}
	for _, s := range snap.Sinks {
		if s.Name == snap.DefaultSink {
			return nil
		}
	}
	return fmt.Errorf("persist: default %q not in sinks", snap.DefaultSink)
}

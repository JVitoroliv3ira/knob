package audio

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
)

// objectState keeps the latest version of each object Knob reads, by ID. PipeWire
// reuses an ID after its object is removed, so a new object replaces the old
// one, and a removal deletes it.
type objectState map[int]pwObject

// apply merges a batch into the state and reports whether the stored objects
// changed. Other objects are not kept, so an ID that now belongs to one of them
// is removed as well. A repeated object is not a change, so an update that
// leaves the devices as they were does not produce a new list.
func (s objectState) apply(objects []pwObject) (changed bool) {
	for _, object := range objects {
		if keeps(object) {
			if prev, ok := s[object.ID]; ok {
				object = mergeMetadata(prev, object)
				if sameObject(prev, object) {
					continue
				}
			}
			s[object.ID] = object
			changed = true
		} else if _, ok := s[object.ID]; ok {
			delete(s, object.ID)
			changed = true
		}
	}
	return changed
}

// mergeMetadata returns next with the entries of prev that it does not
// update. PipeWire sends a metadata update with only the entries that changed,
// so replacing the object would drop the rest. Other objects are sent whole and
// are returned unchanged. An update that cannot be read is returned unchanged
// too, so the decoder reports it.
func mergeMetadata(prev, next pwObject) pwObject {
	if next.Type != metadataType {
		return next
	}
	merged, ok := metadataEntries(prev.Metadata)
	if !ok {
		return next
	}
	updates, ok := metadataEntries(next.Metadata)
	if !ok {
		return next
	}
	for _, update := range updates {
		merged = putEntry(merged, update)
	}
	raw, err := json.Marshal(merged)
	if err != nil {
		return next
	}
	next.Metadata = raw
	return next
}

// metadataEntry reads the key of one entry of a metadata object. A missing or
// null value means the key is removed.
type metadataEntry struct {
	Key   string          `json:"key"`
	Value json.RawMessage `json:"value"`
}

// metadataEntries splits the entries of a metadata object into raw values, so
// they are written back as PipeWire sent them.
func metadataEntries(raw json.RawMessage) ([]json.RawMessage, bool) {
	var entries []json.RawMessage
	if len(raw) == 0 {
		return nil, true
	}
	if json.Unmarshal(raw, &entries) != nil {
		return nil, false
	}
	return entries, true
}

// putEntry replaces the entry with the same key, appends a new key, or removes
// the key when the update has no value.
func putEntry(entries []json.RawMessage, update json.RawMessage) []json.RawMessage {
	var parsed metadataEntry
	if json.Unmarshal(update, &parsed) != nil {
		return entries
	}
	removed := len(parsed.Value) == 0 || bytes.Equal(bytes.TrimSpace(parsed.Value), []byte("null"))
	for i, entry := range entries {
		var current metadataEntry
		if json.Unmarshal(entry, &current) == nil && current.Key == parsed.Key {
			if removed {
				return slices.Delete(entries, i, i+1)
			}
			entries[i] = update
			return entries
		}
	}
	if removed {
		return entries
	}
	return append(entries, update)
}

// endpoints interprets the stored objects in ID order, so the result does not
// depend on the order of the map.
func (s objectState) endpoints() ([]endpoint, error) {
	ids := slices.Sorted(maps.Keys(s))
	objects := make([]pwObject, 0, len(ids))
	for _, id := range ids {
		objects = append(objects, s[id])
	}
	return decodeObjects(objects)
}

// keeps reports whether an object is of a type Knob reads and still exists. A
// removal carries a null info, which is how PipeWire reports a deleted object.
func keeps(object pwObject) bool {
	switch object.Type {
	case nodeType, deviceType, metadataType:
	default:
		return false
	}
	return !bytes.Equal(bytes.TrimSpace(object.Info), []byte("null"))
}

func sameObject(a, b pwObject) bool {
	return a.Type == b.Type && sameJSON(a.Info, b.Info) &&
		sameJSON(a.Props, b.Props) && sameJSON(a.Metadata, b.Metadata)
}

// sameJSON compares two raw values by content, so spacing does not count as a
// change.
func sameJSON(a, b json.RawMessage) bool {
	var compactA, compactB bytes.Buffer
	if json.Compact(&compactA, a) != nil || json.Compact(&compactB, b) != nil {
		return bytes.Equal(a, b)
	}
	return bytes.Equal(compactA.Bytes(), compactB.Bytes())
}

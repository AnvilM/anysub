package export

import "maps"

// merge puts over on top of under: objects are merged recursively, otherwise
// the value of over wins, so arrays are replaced. Neither map is changed; the
// result may share nested values with them.
func merge(under, over map[string]any) map[string]any {
	result := make(map[string]any, len(under)+len(over))
	maps.Copy(result, under)
	for key, value := range over {
		underObject, underOK := result[key].(map[string]any)
		overObject, overOK := value.(map[string]any)
		if underOK && overOK {
			result[key] = merge(underObject, overObject)
			continue
		}
		result[key] = value
	}
	return result
}

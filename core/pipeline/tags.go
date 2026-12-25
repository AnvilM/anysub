package pipeline

import (
	"strconv"

	"anysub/core/model"
)

// assignTags makes the tags of the nodes differ from each other and from the
// reserved ones. In node order, a taken tag gets the first free suffix " #2",
// " #3" and so on.
func assignTags(nodes []*model.Node, reserved []string) {
	taken := make(map[string]bool, len(reserved)+len(nodes))
	for _, tag := range reserved {
		taken[tag] = true
	}
	for _, node := range nodes {
		tag := node.Tag
		for n := 2; taken[tag]; n++ {
			tag = node.Tag + " #" + strconv.Itoa(n)
		}
		node.Tag = tag
		taken[tag] = true
	}
}

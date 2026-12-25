package pipeline

import (
	"fmt"

	"anysub/core/model"
)

// selectUse returns the node or group named by use, or nil. The tag of the
// options overrides that of the scenario.
func (r *run) selectUse() *model.Node {
	tag := r.options.Use
	if tag == "" {
		tag = r.scenario.use
	}
	if tag == "" {
		return nil
	}
	if r.scenario.target == model.TargetLinks {
		r.warnings = append(r.warnings, model.Warning{
			Code:    model.WarningUseIgnored,
			Message: "use does not apply to links",
			Tag:     tag,
		})
		return nil
	}
	// INV COR-13: only an existing outbound of the result is selected.
	node := r.find(tag)
	if node == nil {
		r.warnings = append(r.warnings, model.Warning{
			Code:    model.WarningUseNotFound,
			Message: fmt.Sprintf("use: no outbound tagged %q", tag),
			Tag:     tag,
		})
	}
	return node
}

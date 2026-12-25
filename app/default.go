package app

import "anysub/core"

// defaultScenario is used by a build that names none: a sing-box config without
// templates, filters or steps.
func defaultScenario() core.Scenario {
	return core.Scenario{Target: core.TargetSingBox}
}

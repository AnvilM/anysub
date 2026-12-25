package pipeline

import (
	"errors"
	"fmt"

	"anysub/core/model"
)

// detour sends the connections of the matched nodes through another outbound
// of the current set. Groups and the outbound itself are skipped. Cycles are
// not looked for: the proxy core rejects them.
func (r *run) detour(s *model.DetourStep, matched []*model.Node) error {
	via := r.find(s.Via)
	if via == nil {
		return fmt.Errorf("detour: no outbound tagged %q", s.Via)
	}
	if r.scenario.target == model.TargetXray && via.Protocol == model.ProtocolURLTest {
		return errors.New("detour: Xray cannot connect through a urltest")
	}
	for _, node := range matched {
		// INV COR-3: the first detour rule wins.
		if node.Protocol == model.ProtocolURLTest || node == via || node.Detour != nil {
			continue
		}
		node.Detour = via
	}
	return nil
}

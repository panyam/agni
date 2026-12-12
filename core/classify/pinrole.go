package classify

import (
	"strings"

	"github.com/panyam/agni/core/model"
)

// PinRole derives a pin's role from its declared name, gated by the component's device class for
// the polarity and terminal roles. why is the vocabulary pattern the name matched, and it is "" when
// the role is RoleUnknown. Each vocabulary comes from this lexicon, so a house declares its own
// spelling in --conventions. The built-ins are whole-name anchored, because pin names are short
// vocabulary words and "CLKA" must not read as an anode.
//
// Terminal roles are gated to transistors for the same reason polarity is gated to the diode family,
// since these are the shortest pin names on a board. Ungated, a bare "S" or "D" would mis-role a pin
// on nearly every part, and a wrong role is worse than a missing one, because a topology rule would
// walk a path that does not exist and report on it (WS3-117).
func (v *RoleVocab) PinRole(name string, class ComponentClass) (role model.PinRole, why string) {
	u := strings.ToUpper(strings.TrimSpace(name))
	if u == "" || u == "~" {
		return model.RoleUnknown, ""
	}
	try := func(voc vocab, whole bool, r model.PinRole) bool {
		pat := ""
		if whole {
			pat = voc.matchWhole(u)
		} else {
			pat = voc.match(u)
		}
		if pat == "" {
			return false
		}
		role, why = r, pat
		return true
	}
	switch class {
	case ClassDiode, ClassLED, ClassTVS, ClassZener:
		if try(v.anode, true, model.RoleAnode) || try(v.cathode, true, model.RoleCathode) {
			return role, why
		}
	case ClassTransistor:
		if try(v.gate, false, model.RoleGate) || try(v.source, false, model.RoleSource) || try(v.drain, false, model.RoleDrain) {
			return role, why
		}
	}
	if try(v.ground, false, model.RoleGround) || try(v.rail, false, model.RolePower) {
		return role, why
	}
	return model.RoleUnknown, ""
}

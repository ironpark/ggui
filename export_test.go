package ggui

// CustomRegistryCounts reports, for p's world, how many Custom mounts are
// live, how many parents hold mounts in slots, and how many parents have a
// visit record: what a container's sweep and a scope's disposal must keep
// from leaking.
func CustomRegistryCounts(p *Probe) (mounts, parents, visits int) {
	r := p.world().custom
	if r == nil {
		return 0, 0, 0
	}
	return len(r.mounts), len(r.mountsByParent), len(r.parentVisits)
}

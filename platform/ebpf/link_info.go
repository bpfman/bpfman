package ebpf

import (
	"fmt"

	"github.com/cilium/ebpf/link"

	"github.com/bpfman/bpfman/kernel"
)

// ToKernelLink converts a cilium/ebpf link.Info to a kernel.Link.
func ToKernelLink(info *link.Info) *kernel.Link {
	if info == nil {
		return nil
	}

	kl := &kernel.Link{
		ID:        kernel.LinkID(info.ID),
		ProgramID: kernel.ProgramID(info.Program),
		LinkType:  linkTypeString(info.Type),
	}

	// Extract type-specific fields
	if tracing := info.Tracing(); tracing != nil {
		kl.AttachType = fmt.Sprintf("%d", tracing.AttachType)
		kl.TargetObjID = tracing.TargetObjectId
		kl.TargetBTFId = uint32(tracing.TargetBtfId)
	}
	if xdp := info.XDP(); xdp != nil {
		kl.Ifindex = xdp.Ifindex
	}
	if tcx := info.TCX(); tcx != nil {
		kl.AttachType = fmt.Sprintf("%d", tcx.AttachType)
		kl.Ifindex = tcx.Ifindex
	}
	if cgroup := info.Cgroup(); cgroup != nil {
		kl.AttachType = fmt.Sprintf("%d", cgroup.AttachType)
		kl.CgroupID = cgroup.CgroupId
	}
	if netns := info.NetNs(); netns != nil {
		kl.AttachType = fmt.Sprintf("%d", netns.AttachType)
		kl.NetnsIno = netns.NetnsInode
	}
	if netkit := info.Netkit(); netkit != nil {
		kl.AttachType = fmt.Sprintf("%d", netkit.AttachType)
		kl.Ifindex = netkit.Ifindex
	}
	if kprobeMulti := info.KprobeMulti(); kprobeMulti != nil {
		kl.KprobeMultiCount = kprobeMulti.Count
		kl.KprobeMultiFlags = kprobeMulti.Flags
		kl.KprobeMultiMissed = kprobeMulti.Missed
	}
	if perf := info.PerfEvent(); perf != nil {
		if kprobe := perf.Kprobe(); kprobe != nil {
			kl.KprobeAddress = kprobe.Address
			kl.KprobeMissed = kprobe.Missed
		}
	}
	if netfilter := info.Netfilter(); netfilter != nil {
		kl.NetfilterPf = uint32(netfilter.ProtocolFamily)
		kl.NetfilterHooknum = uint32(netfilter.Hook)
		kl.NetfilterPriority = netfilter.Priority
		kl.NetfilterFlags = netfilter.Flags
	}

	return kl
}

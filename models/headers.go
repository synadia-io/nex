package models

const (
	NexGroupMetaKey     string = "synadia.com/group"
	NexNamespaceMetaKey string = "synadia.com/namespace"

	// While the NATS header ADR allows "/" in headers, nats.go prohibits them.
	// See also:
	// * https://github.com/nats-io/nats-architecture-and-design/blob/main/adr/ADR-4.md#context
	// * https://github.com/nats-io/nats.go/blame/8779dd6f53f77a585d624397241120baffcdf8b6/nats.go#L1022-L1026
	NexGroupHeader     string = "Nex-Group"
	NexNamespaceHeader string = "Nex-Namespace"
)

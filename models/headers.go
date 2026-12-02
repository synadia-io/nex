package models

const (
	NexGroupMetaKey     string = "synadia.com/group"
	NexNamespaceMetaKey string = "synadia.com/namespace"

	// NexGroupHeader and NexNamespaceHeader are NATS header keys. Since nats.go 1.53,
	// a publish fails when a header key holds a "/", as the meta keys do.
	NexGroupHeader     string = "Nex-Group"
	NexNamespaceHeader string = "Nex-Namespace"
)

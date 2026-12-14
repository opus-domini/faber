package updater

// The portal commands as a binary of a named release would run them. A test binary is a
// dev build, which reaches one branch of the version rules and no other.
var (
	RecordPortalAs = recordPortal
	EjectPortalAs  = ejectPortal
)

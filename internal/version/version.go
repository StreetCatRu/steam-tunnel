package version

var (
	// These are overwritten at build time via -ldflags.
	Num     = "dev"
	Commit  = "unknown"
	Date    = "unknown"
)

func String() string {
	return Num
}

func Full() string {
	return "v" + Num + " (" + Commit + ", built " + Date + ")"
}

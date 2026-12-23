package version

import "strings"

var Version = "1.10.2"

func String() string {
	return "v" + strings.TrimPrefix(Version, "v")
}

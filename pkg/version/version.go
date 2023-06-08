package version

import "fmt"

var (
	MajorVersionNumber = 1
	MinorVersionNumber = 0
	RevisionNumber     = 0

	BuildNumber string
	BuildTime   string
	GoVersion   string
)

func PrintVersion() {
	fmt.Printf("Service Version:	%d.%d.%d build-%s\r\n", MajorVersionNumber, MinorVersionNumber, RevisionNumber, BuildNumber)
	fmt.Printf("Git commit:	%s\r\n", BuildNumber)
	fmt.Printf("Build Time:	%s\r\n", BuildTime)
	fmt.Printf("Go Version:	%s\r\n", GoVersion)
}

func FormatVersion() string {
	return fmt.Sprintf("Service Version:	%d.%d.%d build-%s\r\n", MajorVersionNumber, MinorVersionNumber, RevisionNumber, BuildNumber)
}

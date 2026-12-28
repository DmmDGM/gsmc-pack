package format

import (
	"fmt"
	"math"

	"github.com/dmmdgm/gsmc-pack/metadata"
	"github.com/dmmdgm/gsmc-pack/utility"
)

func PrintInvalidMetadata(title string, index, total int) {
	padding := 1 + int(math.Log10(float64(total)))
	Hprintf("", 0, 0, "[%*d/%d] %s\n", padding, index+1, total, title)

	fmt.Print("\n")

	Hprintf("Error:", 1, 7, " Failed to parse metadata.\n")

	fmt.Print("\n")
}

func PrintValidMetadata(index, total int, hash string, metadata metadata.Metadata, locations []string, installations []string) {
	usageStatus := utility.Ternary(len(locations) > 0, "Within Minecraft Instance", "Outside Minecraft Instance")

	var installationStatus string
	switch true {
	case len(installations) > 0:
		installationStatus = "Installed"
	case len(locations) > 0:
		installationStatus = "Untracked"
	default:
		installationStatus = "Ignored"
	}

	padding := 1 + int(math.Log10(float64(total)))
	Hprintf("", 0, 0, "[%*d/%d] %s (%s)\n", padding, index+1, total, metadata.Name, metadata.ID)

	fmt.Print("\n")

	Hprints("Authors:", 1, 15, metadata.Authors, 10, "")

	Hprintf("Description:", 1, 15, "%s\n", metadata.Description)

	Hprintf("Version:", 1, 15, "%s\n", metadata.Version)

	Hprintf("Hash:", 1, 15, "%s (SHA1)\n", hash)

	Hprintf("Locations:", 1, 15, "%s\n", usageStatus)

	if len(locations) > 0 {
		Hprints("", 1, 15, locations, 1, "")
	}

	Hprintf("Installations:", 1, 15, "%s\n", installationStatus)

	if len(installations) > 0 {
		Hprints("", 1, 15, installations, 1, "")
	}

	fmt.Print("\n")
}

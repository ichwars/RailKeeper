package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
)

var releaseVersion = regexp.MustCompile(`^[0-9]+(\.[0-9]+){2,3}(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)

var iconSizes = []int{256, 64, 48, 32, 16}

func main() {
	if len(os.Args) != 5 {
		fmt.Fprintln(os.Stderr, "usage: windows-resources VERSION ICON.png INPUT.exe OUTPUT.exe | setup-assets MARK.png LOGO.png OUTPUT-DIR")
		os.Exit(2)
	}
	var err error
	if os.Args[1] == "setup-assets" {
		err = writeSetupAssets(os.Args[2], os.Args[3], os.Args[4])
	} else {
		err = writeResources(os.Args[1], os.Args[2], os.Args[3], os.Args[4])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func writeResources(release, iconPath, inputPath, outputPath string) error {
	info, err := versionInfo(release, filepath.Base(outputPath))
	if err != nil {
		return err
	}
	img, err := readPNG(iconPath)
	if err != nil {
		return err
	}
	size := max(img.Bounds().Dx(), img.Bounds().Dy())
	icon, err := winres.NewIconFromResizedImage(centerImage(img, size, size, img.Bounds().Dx()), iconSizes)
	if err != nil {
		return err
	}
	input, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer input.Close()
	resources, err := winres.LoadFromEXE(input)
	if err != nil && !errors.Is(err, winres.ErrNoResources) {
		return err
	}
	if _, err := input.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if err := resources.SetIcon(winres.ID(1), icon); err != nil {
		return err
	}
	resources.SetVersionInfo(info)
	if filepath.Base(outputPath) == "Start RailKeeper.exe" {
		manifest := winres.AppManifest{UseCommonControlsV6: true}
		manifest.Identity.Name = "RailKeeper.WindowsLauncher"
		manifest.Identity.Version = [4]uint16{1, 0, 0, 0}
		resources.SetManifest(manifest)
	}
	output, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	if err := resources.WriteToEXE(output, input); err != nil {
		_ = output.Close()
		return err
	}
	return output.Close()
}

func versionInfo(release, filename string) (version.Info, error) {
	var info version.Info
	if !releaseVersion.MatchString(release) {
		return info, fmt.Errorf("invalid RailKeeper release version %q", release)
	}
	numeric, _, prerelease := strings.Cut(release, "-")
	for index, part := range strings.Split(numeric, ".") {
		number, err := strconv.ParseUint(part, 10, 16)
		if err != nil {
			return info, fmt.Errorf("invalid Windows version component %q: %w", part, err)
		}
		info.FileVersion[index] = uint16(number)
	}
	info.ProductVersion = info.FileVersion
	info.Flags.Prerelease = prerelease
	for _, field := range []struct{ key, value string }{
		{version.ProductName, "RailKeeper"},
		{version.ProductVersion, release},
		{version.FileVersion, release},
		{version.FileDescription, "RailKeeper"},
		{version.InternalName, filename},
		{version.OriginalFilename, filename},
	} {
		if err := info.Set(version.LangDefault, field.key, field.value); err != nil {
			return info, err
		}
	}
	return info, nil
}

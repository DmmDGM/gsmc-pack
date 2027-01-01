package internal

import (
	"slices"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
)

func XxprintPackage(hash string, pkg gsmclib.Package, packfile gsmclib.Packfile) {
	loader, loaderOK := gsmclib.UnknownLoader, false
	if slices.Contains(pkg.Environment.Loaders, packfile.Environment.Loader) {
		loader, loaderOK = packfile.Environment.Loader, true
	} else if len(pkg.Environment.Loaders) == 0 {
		loader, loaderOK = gsmclib.UnknownLoader, true
	} else {
		loader, loaderOK = pkg.Environment.Loaders[0], false
	}

	mcversion, mcversionOK := gsmclib.UnknownMCVersion, false
	if slices.Contains(pkg.Environment.MCVersions, packfile.Environment.MCVersion) {
		mcversion, mcversionOK = packfile.Environment.MCVersion, true
	} else if len(pkg.Environment.MCVersions) == 0 {
		mcversion, mcversionOK = gsmclib.UnknownMCVersion, true
	} else {
		mcversion, mcversionOK = pkg.Environment.MCVersions[0], false
	}

	shader, shaderOK := gsmclib.UnknownShader, false
	if slices.Contains(pkg.Environment.Shaders, packfile.Environment.Shader) {
		shader, shaderOK = packfile.Environment.Shader, true
	} else if len(pkg.Environment.Shaders) == 0 {
		shader, shaderOK = gsmclib.UnknownShader, true
	} else {
		shader, shaderOK = pkg.Environment.Shaders[0], false
	}

	Hprintf("Compatibility:", 1, 15, "%s\n", xstrings.Ternary(loaderOK && mcversionOK && shaderOK, "COMPATIBLE", "INCOMPATIBLE"))
	Hprintf("Environment:", 1, 15, "running %s need %s (loader) [%s]\n", packfile.Environment.Loader, loader, xstrings.Ternary(loaderOK, "OK", "ERR"))
	Hprintf("            ", 1, 15, "running %s need %s (shader) [%s]\n", packfile.Environment.Shader, shader, xstrings.Ternary(shaderOK, "OK", "ERR"))
	Hprintf("            ", 1, 15, "running %s need %s (mcversion) [%s]\n", packfile.Environment.MCVersion, mcversion, xstrings.Ternary(mcversionOK, "OK", "ERR"))

	Hprintf("Hash:", 1, 15, "%s (SHA1)\n", hash)

	pkgloaders := xslices.Ensure(pkg.Environment.Loaders, gsmclib.UnknownLoader)
	pkgmcversions := xslices.Ensure(pkg.Environment.MCVersions, gsmclib.UnknownMCVersion)
	pkgshaders := xslices.Ensure(pkg.Environment.Shaders, gsmclib.UnknownShader)
	HprintSlice("Supports:", 1, 15, pkgloaders, 10, packfile.Environment.Loader)
	HprintSlice("         ", 1, 15, pkgshaders, 10, packfile.Environment.Shader)
	HprintSlice("         ", 1, 15, pkgmcversions, 10, packfile.Environment.MCVersion)

	pkgtypes := xslices.Ensure(pkg.Types, gsmclib.UnknownType)
	HprintSlice("Types:", 1, 15, pkgtypes, 10)

	upstreamAPI := xstrings.Or(pkg.Upstream.API, gsmclib.UnknownAPI)
	upstreamID := xstrings.Or(pkg.Upstream.ID, "---")
	upstreamTag := xstrings.Or(pkg.Upstream.Tag, "---")
	upstreamURL := xstrings.Or(pkg.Upstream.URL, "(no url)")
	Hprintf("Upstream:", 1, 15, "%s:%s@%s\n", upstreamAPI, upstreamID, upstreamTag)
	Hprintf("         ", 1, 15, "%s\n", upstreamURL)
}

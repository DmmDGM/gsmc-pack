package internal

import (
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
)

func XxprintPackage(hash string, pkg gsmclib.Package, packfile gsmclib.Packfile) {
	whichloader := packfile.Environment.Loader.Which(pkg.Environment.Loaders)
	whichmcversion := packfile.Environment.MCVersion.Which(pkg.Environment.MCVersions)
	whichshader := packfile.Environment.Shader.Which(pkg.Environment.Shaders)
	loaderOK := whichloader != gsmclib.UnknownLoader
	mcversionOK := whichmcversion != gsmclib.UnknownMCVersion
	shaderOK := whichshader != gsmclib.UnknownShader
	envOK := loaderOK && mcversionOK && shaderOK
	Hprintf("Compatibility:", 1, 15, "%s\n", xstrings.Ternary(envOK, "COMPATIBLE", "INCOMPATIBLE"))

	envloader := packfile.Environment.Loader.Or(gsmclib.UnknownLoader)
	envmcversion := packfile.Environment.MCVersion.Or(gsmclib.UnknownMCVersion)
	envshader := packfile.Environment.Shader.Or(gsmclib.UnknownShader)
	pkgloader := whichloader.Or(xslices.Ensure(pkg.Environment.Loaders, gsmclib.NoLoader)[0])
	pkgmcversion := whichmcversion.Or(xslices.Ensure(pkg.Environment.MCVersions, gsmclib.LatestMCVersion)[0])
	pkgshader := whichshader.Or(xslices.Ensure(pkg.Environment.Shaders, gsmclib.NoShader)[0])
	Hprintf("Environment:", 1, 15, "running %s got %s (loader) [%s]\n", envloader, pkgloader, xstrings.Ternary(loaderOK, "OK", "ERR"))
	Hprintf("            ", 1, 15, "running %s got %s (shader) [%s]\n", envshader, pkgshader, xstrings.Ternary(shaderOK, "OK", "ERR"))
	Hprintf("            ", 1, 15, "running %s got %s (mcversion) [%s]\n", envmcversion, pkgmcversion, xstrings.Ternary(mcversionOK, "OK", "ERR"))

	xhash := xstrings.Or(hash, "(no hash)")
	Hprintf("Hash:", 1, 15, "%s (SHA1)\n", xhash)

	pkgloaders := xslices.Ensure(pkg.Environment.Loaders, gsmclib.UnknownLoader)
	pkgmcversions := xslices.Ensure(pkg.Environment.MCVersions, gsmclib.UnknownMCVersion)
	pkgshaders := xslices.Ensure(pkg.Environment.Shaders, gsmclib.UnknownShader)
	HprintSlice("Supports:", 1, 15, pkgloaders, 10, whichloader)
	HprintSlice("         ", 1, 15, pkgshaders, 10, whichshader)
	HprintSlice("         ", 1, 15, pkgmcversions, 10, whichmcversion)

	pkgtypes := xslices.Ensure(pkg.Types, gsmclib.UnknownType)
	HprintSlice("Types:", 1, 15, pkgtypes, 10)

	upstreamAPI := xstrings.Or(pkg.Upstream.API, gsmclib.UnknownAPI)
	upstreamID := xstrings.Or(pkg.Upstream.ID, "?")
	upstreamTag := xstrings.Or(pkg.Upstream.Tag, "?")
	upstreamURL := xstrings.Or(pkg.Upstream.URL, "(no url)")
	Hprintf("Upstream:", 1, 15, "%s:%s@%s\n", upstreamAPI, upstreamID, upstreamTag)
	Hprintf("         ", 1, 15, "%s\n", upstreamURL)
}

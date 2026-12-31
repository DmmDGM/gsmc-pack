package internal

import (
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility/xslices"
	"github.com/dmmdgm/gsmc-pack/utility/xstrings"
)

func XxprintPackage(hash string, pkg gsmclib.Package, packfile gsmclib.Packfile) {
	envloader := gsmclib.CoerceLoader(packfile.Environment.Loader)
	envmcversion := gsmclib.CoerceMCVersion(packfile.Environment.MCVersion)
	envshader := gsmclib.CoerceShader(packfile.Environment.Shader)

	loaderOK := whichloader != gsmclib.UnknownLoader
	mcversionOK := whichmcversion != gsmclib.UnknownMCVersion
	shaderOK := whichshader != gsmclib.UnknownShader
	whichloader := envloader.Which(pkg.Environment.Loaders)
	whichmcversion := envmcversion.Which(pkg.Environment.MCVersions)
	whichshader := envshader.Which(pkg.Environment.Shaders)
	envOK := loaderOK && mcversionOK && shaderOK
	Hprintf("Compatibility:", 1, 15, "%s\n", xstrings.Ternary(envOK, "COMPATIBLE", "INCOMPATIBLE"))

	pkgloader := gsmclib.EnsureLoader(whichloader, xslices.Ensure(pkg.Environment.Loaders, gsmclib.VanillaLoader)[0])
	pkgmcversion := gsmclib.EnsureMCVersion(whichmcversion, xslices.Ensure(pkg.Environment.MCVersions, gsmclib.LatestMCVersion)[0])
	pkgshader := gsmclib.EnsureShader(whichshader, xslices.Ensure(pkg.Environment.Shaders, gsmclib.VanillaShader)[0])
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

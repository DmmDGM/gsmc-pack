package gsmclib

import (
	"github.com/dmmdgm/gsmc-pack/utility"
)

type Package struct {
	Environment PolyEnvironment `json:"environment"`
	Types       []Type          `json:"types"`
	Upstream    Upstream        `json:"upstream"`
}

func NewPackage() Package {
	return Package{
		Environment: NewPolyEnvironment(),
		Types:       []Type{AnyType},
		Upstream:    NewUpstream(),
	}
}

func NewUnknownPackage() Package {
	return Package{
		Environment: NewUnknownPolyEnvironment(),
		Types:       []Type{UnknownType},
		Upstream:    NewUnknownUpstream(),
	}
}

func (pkg Package) WithoutUnknown() Package {
	pkg.Environment = pkg.Environment.WithoutUnknown()

	pkgtypeFilter := func(_ int, pkgtype Type) bool { return CoerceType(pkgtype) != UnknownType }
	pkgtypes := utility.FilterFuncSlice(pkg.Types, pkgtypeFilter)
	pkgtypes = utility.CompactSlice(pkgtypes)
	pkgtypes = utility.EnsureSlice(pkgtypes, AnyType)
	pkg.Types = pkgtypes

	pkg.Upstream = pkg.Upstream.WithoutUnknown()

	return pkg
}

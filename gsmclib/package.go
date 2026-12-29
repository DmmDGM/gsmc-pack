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
	pkg.Types = utility.FilterFuncSlice(pkg.Types, pkgtypeFilter)
	pkg.Types = utility.CompactSlice(pkg.Types)
	pkg.Types = utility.EnsureSlice(pkg.Types, AnyType)

	pkg.Upstream = pkg.Upstream.WithoutUnknown()

	return pkg
}
